# Phase 10: generation that an edit does not interrupt

Status: done

Goal: a change to the spec leaves running the stages that it does not bear on, and going back to the spec as it was
before the last change, as undoing it does, generates nothing.

Taken from the [backlog](backlog.md) on 2026-12-30. See the notes of [phase 9](phase-9-kept-maps.md), which left an
edit abandoning whatever was running and undo generating again what the edit had changed.

## Approach

- A tier of a node's map is no longer made by the call that first asks for it, on that call's goroutine and under
  its context. It is a making: a goroutine of its own that runs the tier's stages under a context of its own, which
  every atlas revised from the one that started it shares.
- A making goes on for as long as a node of some atlas holds it. An atlas holds a making for a node while a call to
  `Atlas.Node` is at work on that node or on one below it, and from when the atlas is revised from another until the
  node is first asked for, which covers the moment between the cancellation of the old call and the arrival of the
  new one. When the last hold goes, the making is stopped. Canceling a call therefore still stops the stages it alone
  was waiting for, and no longer stops the ones that another call wants too.
- `Atlas.Revise` gives the new atlas a hold on each making that is running if the spec still gives every answer that
  its stages have had so far, and the same is so of what it was made from: the tiers before it, and its parent's map
  of the tier. The old atlas lets go of what none of its calls is waiting for. When the new atlas comes to that tier
  of the node, it takes the making, waits for it, and checks the answers once more when it is done, since its stages
  may have asked more by then. A making that fails the check is left to whoever else holds it, and another is
  started.
- An atlas looks for a making in what it settled on itself, then in what the atlas it was revised from settled on,
  then in what that one looked in. What the atlas before had is kept until this atlas is revised in turn, so the maps
  of the spec as it was before the last change are still there to be found. Those of the spec before that are let go
  once this atlas has the node's map.
- The app needs little: it revises the atlas before it cancels the calls of the old one, leaves the progress that a
  tab shows as it is until the new call reports its own, and has the atlas forget everything when a world is closed.

## Tasks

- [x] `model/gen`: makings, which run apart from the calls that wait for them, and the holds that keep them going.
- [x] `model/gen`: a revised atlas keeps going and takes the makings that still serve, and keeps what the atlas
      before it had of each node.
- [x] `ux`: the progress shown stays across an edit, and a closed world's atlas lets go of what it kept going.
- [x] Tests: a stage that is running when an atlas is revised goes on if the change does not bear on it, also when
      the atlas is revised twice before anything is asked of it, and is stopped if the change bears on what it was
      told, on a tier before its own or on its parent's map. Of two calls waiting for a stage, canceling one leaves it
      running. Going back to the spec before the last change generates nothing, and going back two changes does.

## Notes and deviations

- Rich chose on 2026-12-30 to keep the maps of one earlier spec, over none and over three. After a change that
  alters terrain, a world's maps can therefore take up to twice the memory they did, until the next change.
- Timed on the seed "demo". With the world and `c1` there, the region `c1/r3` takes 2.08 s. Naming another region
  0.50 s, 0.55 s and 1.16 s into that, as its climate, hydrology and roads stages start, has the region done 2.04 to
  2.07 s after it was started, with each of its stages run once. Before, the tier that was running started over.
- Generating `c1` afresh with `c1/r3` open takes 3.9 s. Undoing that takes 17 µs and redoing it 27 µs.
- A making that an edit does bear on is stopped, once no call of the old atlas is waiting for it, if the edit bears
  on an answer that its stages have had, on a tier before its own or on its parent's map of the tier. If the edit
  bears only on an answer that one of its stages has yet to ask for, the making runs to its end and the tier is then
  made again.
- If the spec before the last change was itself being generated when it was changed, what is kept of it is what had
  been made by then, so undoing takes up where that left off.
- Going back two changes generates again whatever both changed, as before.
- A call that is canceled returns at once, without waiting for the stage that is running to notice. Progress is now
  reported from the goroutine that runs the stage, not from the caller's, and must not ask an atlas for a node.
- The latest progress of a making is passed to a call that takes it up, so a tab's progress row shows where the
  stage is, not the start.
- No test of the app covers a change made while a map is being generated, since a test cannot hold a stage of the
  real pipeline at a known point. The atlas's tests cover it with stages made for the purpose.
- A sub-agent reviewed the atlas's locking and holds before the phase was closed. It found six defects, all of
  which were fixed: a revised atlas kept going a making whose earlier tier or parent's map the change bore on; two
  calls at work on one node could go by different maps of its parent if the parent was forgotten between them; a
  failure could be returned to a call on an atlas whose spec would not have caused it; a stage that returned a
  cancellation error without having been stopped was run again without end; `Atlas.Ready` could take a hold that
  nothing let go of; and a canceled call could stop a making of a node above its own just before another call came
  to wait for it. The first and the fourth have tests. The others need a forgotten node or a race that a test cannot
  arrange, and have none.

## Verification

- Step 1: `./build.sh -a` passes.
- The timings above come from a test that was not kept. It revised the atlas of "demo" as a given stage of the
  region reported its start, and recorded the stages that ran.
- The app was not run by hand.
