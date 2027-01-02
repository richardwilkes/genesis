// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"bufio"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/xio"
)

const (
	// cacheMagic starts each file of a cache that holds a map, overviewMagic each that holds an overview, coarseMagic
	// each that holds the land of a coarse map and seasonsMagic each that holds the seasons of a map that goes without
	// them. They change whenever the form of the files does.
	cacheMagic    = "genesis map 4\n"
	overviewMagic = "genesis overview 2\n"
	coarseMagic   = "genesis coarse 2\n"
	seasonsMagic  = "genesis seasons 1\n"
	// cacheTemp starts the name of a file that is still being written.
	cacheTemp = "new-"
	// cacheTempAge is how old a file that was being written has to be for it to be taken as abandoned.
	cacheTempAge = time.Hour
	// cacheNameLength is how long the names of a cache's folders are, and the start of the name of each of its files,
	// which stands for what the file holds. cacheMarkLength is how long what follows that is, which marks the program
	// that wrote the file.
	cacheNameLength = 32
	cacheMarkLength = 8
	// cacheSpare ends the name of a file that is spare.
	cacheSpare = "-spare"
	hexDigits  = "0123456789abcdef"
)

var (
	// errOther is returned for a file whose map was made for a spec that says something else.
	errOther = errors.New("the map is of another spec")
	// started is when the program was started, as nearly as it can tell.
	started = time.Now()
)

// Cache keeps generated maps in files, so that an atlas need not generate again what any atlas has generated before.
// A map is only ever read by the program that wrote it, since nothing else says that another build generates the
// same. Files are deleted once all of them take more room than the cache is allowed: first those that another program
// wrote, then the program's spare ones, which are the maps of regions and take much room for what they save, and
// then the rest, which are the maps of the world and of continents and what was cut from the maps of regions. Of each
// kind, those that were used the longest ago go first. A Cache is safe for concurrent use, and so are its files, by
// every program that keeps them in the same directory. A nil Cache keeps nothing.
type Cache struct {
	// tag returns what identifies the program, or nothing if that cannot be told, in which case nothing is kept.
	tag     func() string
	dir     string
	pending sync.WaitGroup
	limit   atomic.Int64
	// used is how many bytes the files took when they were last counted, plus those of the files written since.
	used     atomic.Int64
	trimming sync.Mutex
	warned   atomic.Bool
}

// OpenCache returns a cache that keeps its files in dir, which need not exist yet, and lets them take up to limit
// bytes between them. It keeps nothing if limit is 0.
func OpenCache(dir string, limit int64) *Cache {
	// The program's file is read now, while it is still the program that is running.
	go programTag()
	return newCache(dir, limit, programTag)
}

func newCache(dir string, limit int64, tag func() string) *Cache {
	c := &Cache{dir: dir, tag: tag}
	c.SetLimit(limit)
	return c
}

// programTag returns a hash of the file of the program that is running, or nothing if that cannot be had.
var programTag = sync.OnceValue(func() string {
	path, err := os.Executable()
	var tag string
	if err == nil {
		tag, err = tagOf(path, started)
	}
	if err != nil {
		errs.Log(errs.NewWithCause("unable to tell which build this is, so no generated maps are kept on disk", err))
	}
	return tag
})

// tagOf returns a hash of the file of a program that was started at the given time. It fails if the file has changed
// since, as it does when the program is built again while it runs, since it is then another program's.
func tagOf(path string, since time.Time) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer xio.CloseIgnoringErrors(f)
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if info.ModTime().After(since) {
		return "", errors.New("the program's file has changed since it was started")
	}
	hash := sha256.New()
	if _, err = io.Copy(hash, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// cacheName returns whether a name is one that the cache gives a folder, or starts the name of a file with.
func cacheName(name string) bool {
	return len(name) == cacheNameLength && strings.Trim(name, hexDigits) == ""
}

// cacheFile returns what the name of a file of a cache says: what stands for what the file holds, what marks the
// program that wrote it, and whether it is spare. ok is false for a name that the cache does not give.
func cacheFile(name string) (id, mark string, spare, ok bool) {
	rest, spare := strings.CutSuffix(name, cacheSpare)
	id, mark, marked := strings.Cut(rest, "-")
	if !cacheName(id) {
		return "", "", false, false
	}
	if !marked {
		// A build from before the names said which program wrote a file gave it this much of a name.
		return id, "", false, !spare
	}
	return id, mark, spare, len(mark) == cacheMarkLength && strings.Trim(mark, hexDigits) == ""
}

// mark returns what the names of the files that the program writes say of it, or nothing if the program cannot be
// told.
func (c *Cache) mark() string {
	tag := c.tag()
	if tag == "" {
		return ""
	}
	return digestOf("mark", tag)[:cacheMarkLength]
}

// fileName returns the name of the file that holds what an id stands for.
func (c *Cache) fileName(id string, spare bool) string {
	name := id + "-" + c.mark()
	if spare {
		name += cacheSpare
	}
	return name
}

// digestOf returns a name for the parts, which no other parts have.
func digestOf(parts ...string) string {
	hash := sha256.New()
	var length [8]byte
	for _, part := range parts {
		binary.LittleEndian.PutUint64(length[:], uint64(len(part)))
		hash.Write(length[:])
		hash.Write([]byte(part))
	}
	return hex.EncodeToString(hash.Sum(nil))[:cacheNameLength]
}

// SetLimit sets how many bytes the files of the cache may take between them, and has files deleted if they take more.
// A limit of 0 has all of them deleted, and nothing kept from then on.
func (c *Cache) SetLimit(limit int64) {
	c.limit.Store(max(limit, 0))
	c.pending.Go(c.trim)
}

// Wait returns once nothing is being written or deleted.
func (c *Cache) Wait() {
	c.pending.Wait()
}

// folder returns the directory that holds the maps that were made from what a key stands for, or nothing if the
// cache keeps nothing.
func (c *Cache) folder(key string) string {
	if c == nil || c.limit.Load() == 0 {
		return ""
	}
	tag := c.tag()
	if tag == "" {
		return ""
	}
	return filepath.Join(c.dir, digestOf(tag, key))
}

// load fills in m with the map that was kept under a key for a spec that says of the world all that the stages which
// made the map were told, given the map of the tier before it, which is nil if there is none. It returns what they
// were told and what identifies the map. ok is false if no such map is kept, in which case m is as it was.
func (c *Cache) load(ctx context.Context, s *spec.Spec, key string, m, base *Map) (list []told, id string, ok bool) {
	folder := c.folder(key)
	if folder == "" {
		return nil, "", false
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, "", false
	}
	for _, entry := range entries {
		var named bool
		if id, _, _, named = cacheFile(entry.Name()); !named {
			continue
		}
		file := filepath.Join(folder, entry.Name())
		switch list, err = readMap(ctx, s, key, file, m, base); {
		case err == nil:
			now := time.Now()
			_ = os.Chtimes(file, now, now) //nolint:errcheck // The file is then only deleted sooner than it might be
			return list, id, true
		case ctx.Err() != nil:
			return nil, "", false
		case errors.Is(err, errDamaged):
			slog.Warn("deleted a generated map that could not be read", "file", file, "error", err)
			_ = os.Remove(file) //nolint:errcheck // It is tried again the next time
		}
	}
	return nil, "", false
}

// readMap fills in m with the map in a file that was kept under a key, as load does, and returns what the stages
// that made it were told. The error is errOther if that is not what the spec says, and errDamaged if the file does not
// hold what was written to it.
func readMap(ctx context.Context, s *spec.Spec, key, file string, m, base *Map) (list []told, err error) {
	// What is read goes into a copy, so that a file that turns out to be damaged leaves the map as it was.
	read := *m
	if list, err = readKept(ctx, s, key, file, cacheMagic, func(r *mapReader) { r.fields(ctx, &read, base) }); err == nil {
		*m = read
	}
	return list, err
}

// readKept reads a file that was kept under a key and starts with magic, by having fields read what follows what the
// stages were told, which it returns. The error is errOther if that is not what the spec says, in which case fields is
// not called, and errDamaged if the file does not hold what was written to it.
func readKept(ctx context.Context, s *spec.Spec, key, file, magic string, fields func(r *mapReader)) ([]told, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer xio.CloseIgnoringErrors(f)
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	var sum partSum
	buffered := bufio.NewReader(f)
	var trailer [4]byte
	r := mapReader{in: buffered, sum: &sum, left: info.Size() - int64(len(trailer))}
	start := make([]byte, len(magic))
	r.read(start)
	if r.err == nil && string(start) != magic {
		r.err = errDamaged
	}
	list := r.told()
	// The file is named for what its stages were told.
	if id, _, _, _ := cacheFile(filepath.Base(file)); r.err == nil && identify(key, list) != id {
		r.err = errDamaged
	}
	if r.err != nil {
		return nil, damaged(r.err)
	}
	if !agrees(list, s) {
		return nil, errOther
	}
	fields(&r)
	if r.err == nil && r.left != 0 {
		r.err = errDamaged
	}
	if r.err == nil {
		_, r.err = io.ReadFull(buffered, trailer[:])
	}
	if r.err == nil && binary.LittleEndian.Uint32(trailer[:]) != sum.sum() {
		r.err = errDamaged
	}
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case r.err != nil:
		return nil, damaged(r.err)
	}
	return list, nil
}

// damaged returns an error as one of a file that does not hold what was written to it.
func damaged(err error) error {
	if errors.Is(err, errDamaged) {
		return err
	}
	return errors.Join(errDamaged, err)
}

// store keeps a map under a key and what identifies it, along with what the stages that made it were told, given the
// map of the tier before it, which is nil if there is none. The file of a map below a continent's is spare.
func (c *Cache) store(key, id string, list []told, m, base *Map) {
	folder := c.folder(key)
	if folder == "" {
		return
	}
	file := filepath.Join(folder, c.fileName(id, m.Path.Level() > level.Continent))
	if _, err := os.Stat(file); err == nil {
		return
	}
	c.kept(file, func() (int64, error) { return writeMap(folder, file, list, m, base) })
}

// writeMap writes a map to a file in a folder, as store keeps it, and returns how many bytes the file takes.
func writeMap(folder, file string, list []told, m, base *Map) (size int64, err error) {
	return writeKept(folder, file, cacheMagic, list, func(w *mapWriter) { w.fields(m, base) })
}

// writeKept writes a file in a folder that starts with magic and what the stages were told, by having fields write
// what follows, and returns how many bytes the file takes.
func writeKept(folder, file, magic string, list []told, fields func(w *mapWriter)) (size int64, err error) {
	// The folder may be deleted, as one that holds nothing, between its being made and the file's.
	var f *os.File
	for range 2 {
		if err = os.MkdirAll(folder, 0o755); err != nil {
			return 0, err
		}
		if f, err = os.CreateTemp(folder, cacheTemp); !errors.Is(err, fs.ErrNotExist) {
			break
		}
	}
	if err != nil {
		return 0, err
	}
	var sum partSum
	buffered := bufio.NewWriter(f)
	w := mapWriter{out: buffered, sum: &sum}
	w.write([]byte(magic))
	w.told(list)
	fields(&w)
	err = w.err
	if err == nil {
		_, err = buffered.Write(binary.LittleEndian.AppendUint32(nil, sum.sum()))
	}
	if err == nil {
		err = buffered.Flush()
	}
	if err == nil {
		size, err = f.Seek(0, io.SeekCurrent)
	}
	if err = errors.Join(err, f.Close()); err == nil {
		// The file only has its name once all of it is there, so that nothing ever reads part of one.
		err = os.Rename(f.Name(), file)
	}
	if err != nil {
		_ = os.Remove(f.Name()) //nolint:errcheck // It is deleted later, as one that was abandoned
	}
	return size, err
}

// loadOverview returns the overview that was kept under a key for a spec that says of the world all that the stages
// which made the region's map were told, and what they were told. ok is false if no such overview is kept. The
// overview comes without its path and the map of its continent, which the key stands for.
func (c *Cache) loadOverview(ctx context.Context, s *spec.Spec, key string) (o *Overview, list []told, ok bool) {
	list, ok = c.loadCut(ctx, s, key, overviewMagic, func(r *mapReader) {
		o = &Overview{}
		r.overview(o)
	})
	return o, list, ok
}

// storeOverview keeps an overview under a key, along with what the stages that made the region's map were told.
func (c *Cache) storeOverview(key string, list []told, o *Overview) {
	c.storeCut(key, list, overviewMagic, false, func(w *mapWriter) { w.overview(o) })
}

// loadCoarse returns what landOf gave of the map of a region, as it was kept under a key for a spec that says of the
// world all that the stages which made that map were told, and what they were told. ok is false if none is kept.
func (c *Cache) loadCoarse(ctx context.Context, s *spec.Spec, key string) (land *Map, list []told, ok bool) {
	list, ok = c.loadCut(ctx, s, key, coarseMagic, func(r *mapReader) {
		land = &Map{}
		r.land(land)
	})
	return land, list, ok
}

// storeCoarse keeps what landOf gives of the map of a region under a key, along with what the stages that made the
// map were told. It asks for the land only if it has none under the key.
func (c *Cache) storeCoarse(key string, list []told, land func() *Map) {
	c.storeCut(key, list, coarseMagic, false, func(w *mapWriter) { w.land(land()) })
}

// loadSeasons returns the seasons that were kept under a key for a spec that says of the world all that the stages
// which made them were told. ok is false if none are kept.
func (c *Cache) loadSeasons(ctx context.Context, s *spec.Spec, key string) (seasons *Seasons, ok bool) {
	_, ok = c.loadCut(ctx, s, key, seasonsMagic, func(r *mapReader) {
		seasons = &Seasons{}
		r.seasons(seasons)
	})
	return seasons, ok
}

// storeSeasons keeps the seasons of a map under a key, along with what the stages that made them were told. The file
// is spare, as that of the map is.
func (c *Cache) storeSeasons(key string, list []told, seasons *Seasons) {
	c.storeCut(key, list, seasonsMagic, true, func(w *mapWriter) { w.seasons(seasons) })
}

// has reports whether anything is kept under a key.
func (c *Cache) has(key string) bool {
	folder := c.folder(key)
	if folder == "" {
		return false
	}
	entries, err := os.ReadDir(folder)
	return err == nil && slices.ContainsFunc(entries, func(entry os.DirEntry) bool {
		_, _, _, named := cacheFile(entry.Name())
		return named
	})
}

// loadCut has fields read what was cut from the map of a region and kept under a key in a file that starts with
// magic, for a spec that says of the world all that the stages which made the map were told, and returns what they
// were told. ok is false if nothing of the kind is kept. fields may be called for more than one file, and what it
// read stands only for the last.
func (c *Cache) loadCut(ctx context.Context, s *spec.Spec, key, magic string, fields func(r *mapReader)) (list []told, ok bool) {
	folder := c.folder(key)
	if folder == "" {
		return nil, false
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, false
	}
	for _, entry := range entries {
		if _, _, _, named := cacheFile(entry.Name()); !named {
			continue
		}
		file := filepath.Join(folder, entry.Name())
		switch list, err = readKept(ctx, s, key, file, magic, fields); {
		case err == nil:
			now := time.Now()
			_ = os.Chtimes(file, now, now) //nolint:errcheck // The file is then only deleted sooner than it might be
			return list, true
		case ctx.Err() != nil:
			return nil, false
		case errors.Is(err, errDamaged):
			slog.Warn("deleted what was cut from a generated map and could not be read", "file", file, "error", err)
			_ = os.Remove(file) //nolint:errcheck // It is tried again the next time
		}
	}
	return nil, false
}

// storeCut keeps what was cut from the map of a region under a key, in a file that starts with magic and what the
// stages that made the map were told, by having fields write what follows. The file is spare if spare is true. It
// does nothing if such a file is there.
func (c *Cache) storeCut(key string, list []told, magic string, spare bool, fields func(w *mapWriter)) {
	folder := c.folder(key)
	if folder == "" {
		return
	}
	file := filepath.Join(folder, c.fileName(identify(key, list), spare))
	if _, err := os.Stat(file); err == nil {
		return
	}
	c.kept(file, func() (int64, error) { return writeKept(folder, file, magic, list, fields) })
}

// kept counts the file that write has written, and has files deleted if all of them now take more room than they
// may.
func (c *Cache) kept(file string, write func() (int64, error)) {
	size, err := write()
	if err != nil {
		if c.warned.CompareAndSwap(false, true) {
			errs.Log(errs.NewWithCause("unable to keep what was generated on disk", err), "file", file)
		}
		return
	}
	// Counted while nothing is being deleted, so that the count made then does not take the place of this one.
	c.trimming.Lock()
	over := c.used.Add(size) > c.limit.Load()
	c.trimming.Unlock()
	if over {
		c.trim()
	}
}

// trim deletes files of the cache for as long as all of them take more room than they may, and those that were being
// written long ago. Those that another program wrote go first, then the program's spare ones, then the rest, and of
// each kind those that were used the longest ago. It leaves alone anything that is not a file of a cache.
func (c *Cache) trim() {
	c.trimming.Lock()
	defer c.trimming.Unlock()
	// The rank of a file is 0 if another program wrote it, 1 if it is spare and 2 otherwise.
	type kept struct {
		used time.Time
		path string
		size int64
		rank int
	}
	own := c.mark()
	var all []kept
	var total int64
	folders, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	for _, folder := range folders {
		if !cacheName(folder.Name()) || !folder.IsDir() {
			continue
		}
		var files []os.DirEntry
		if files, err = os.ReadDir(filepath.Join(c.dir, folder.Name())); err != nil {
			continue
		}
		for _, file := range files {
			var info os.FileInfo
			if info, err = file.Info(); err != nil || !info.Mode().IsRegular() {
				continue
			}
			path := filepath.Join(c.dir, folder.Name(), file.Name())
			_, mark, spare, named := cacheFile(file.Name())
			switch {
			case named:
				one := kept{path: path, size: info.Size(), used: info.ModTime()}
				if own != "" && mark == own {
					one.rank = 2
					if spare {
						one.rank = 1
					}
				}
				all = append(all, one)
				total += info.Size()
			case strings.HasPrefix(file.Name(), cacheTemp) && time.Since(info.ModTime()) > cacheTempAge:
				_ = os.Remove(path) //nolint:errcheck // It is tried again the next time
			}
		}
	}
	slices.SortFunc(all, func(a, b kept) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), a.used.Compare(b.used), cmp.Compare(a.path, b.path))
	})
	limit := c.limit.Load()
	for _, one := range all {
		if total <= limit {
			break
		}
		if os.Remove(one.path) == nil {
			total -= one.size
			_ = os.Remove(filepath.Dir(one.path)) //nolint:errcheck // Which fails for as long as it holds a file
		}
	}
	c.used.Store(total)
}
