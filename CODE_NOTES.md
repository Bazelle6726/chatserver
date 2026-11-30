# Code notes

Comments that left the code, kept word for word. Each entry says where the
comment was (file, the enclosing function or type, and the line number when
it moved; lines drift, so go by the name) and why it left.

## internal/hub/pool.go

### `type Pool struct`, field `banned` (line 18 at move)
Why moved: stale: the moderation admin moved into the service layer, so there
is no Admin type any more. The comment was reworded in place in commit
df0602c (now "e.g. a moderation.List's IsBanned method"); this is the
original text.
> e.g. an Admin's IsBanned method

## internal/service/service.go

### `func withSuffix` (line 539 at move)
Why moved: stale: the suffix is now 4 decimal digits, not hex (the fuzz fix
for a Cyrillic player name in df0602c). The comment was reworded
in place in commit df0602c (now "4 random digits"); this is the original
text.
> withSuffix adds "-" and 4 random hex digits to base, shortening base if
> needed so the result is still a valid length.

## internal/chat/history_fuzz_test.go

### `func FuzzHistoryKeepsNewest` (lines 9-15 at move)
Status: explains
> LastN's doc promises: "returns up to n of the newest messages, oldest
> first", from a history that "keeps at most maxHistory messages". The ring
> buffer is easy to get subtly wrong (where "oldest" is after wrapping), so
> compare it with the obvious model, a plain list, after any mix of adds and
> reads.
>
>	go test ./internal/chat -run XXX -fuzz FuzzHistoryKeepsNewest -fuzztime 50s

### `func FuzzHistoryKeepsNewest`, `var all` (line 25 at move)
Status: explains
> every message ever added, oldest first

### `func FuzzHistoryKeepsNewest`, `n :=` (line 35 at move)
Status: explains
> -1 up to size+1: below, inside and past the cap

## internal/moderation/roundtrip_fuzz_test.go

### `func FuzzSaveThenLoadKeepsTheList` (lines 9-13 at move)
Status: explains
> Saving the list writes it to its file "so changes survive a restart"
> (service.saveWords). So whatever an admin has banned must come back
> exactly from Load after Save: no word lost, none changed, none added.
>
>	go test ./internal/moderation -run XXX -fuzz FuzzSaveThenLoadKeepsTheList -fuzztime 50s

## internal/ratelimit/ratelimit_fuzz_test.go

### `func FuzzNeverMoreThanTheBucket` (lines 8-15 at move)
Status: explains
> The package promises "N a second on average, in bursts of up to M", and
> that forgetting an idle key "loses nothing" (a bucket idle that long is
> full anyway). Together: in any stretch of time T, a key gets at most
> burst + perSecond*T events allowed. Check it for any rate, burst and
> pattern of requests, including gaps long enough for the sweep to forget
> the key.
>
>	go test ./internal/ratelimit -run XXX -fuzz FuzzNeverMoreThanTheBucket -fuzztime 50s

### `func FuzzNeverMoreThanTheBucket`, `perSecond :=` (line 23 at move)
Status: explains
> 0.25 to 63.75 a second

### `func FuzzNeverMoreThanTheBucket`, the `for _, g := range gaps` loop (lines 29-30 at move)
Status: explains
> Mostly short steps; a high byte is a long pause (up to ~2 min),
> past the idle time, so the key gets forgotten and recreated.

## web/src/App.jsx

### `function App` (lines 15-17 at move)
Why moved: stale: useCallback is banned by the ESLint `no-restricted-imports`
rule, and no child uses these functions in effect dependencies any more (the
live feed lives in roomFeed.js and keeps the callbacks it was created with).
> useCallback keeps these the same function between renders. Children use
> them in effect dependencies, and a new function each render would restart
> those effects (reconnecting the live feed) every time the status changed.

### `const userAtLoad` (lines 8-9 at move)
Status: explains
> After a reload, the session cookie may still be good: ask who we are.
> A 401 just means not signed in.

### `function App`, state `me` (line 14 at move)
Status: explains
> {id, name, role}

### `function App`, state `room` (line 15 at move)
Status: explains
> {id, name, members}

### `function App`, state `joins` (line 17 at move)
Status: explains
> bumped after each join, so the room list refreshes its counts

### `function App`, `const joined` (line 19 at move)
Status: explains
> In a transition, so the room list keeps showing while it reloads.

### `function App`, `async function signOut` (line 31 at move)
Status: explains
> ends the session and clears the cookie

## web/src/components/ChatRoom.jsx

### `function ChatRoom`, inside its first `useEffect` (line 49 at move)
Why moved: stale: the effect is gone. The feed now stops in roomFeed.js when
the last component unsubscribes from useSyncExternalStore.
> Cleanup: runs when the room changes or the component goes away.

### `function ChatRoom` (lines 5-6 at move)
Status: explains (the joining, live feed and history now happen in
web/src/roomFeed.js, which OpenRoom reads)
> One open room: joins it, starts the live feed, loads the history, and lets
> you post. App gives it a new key per room, so switching rooms starts fresh.

### `function OpenRoom`, `async function send` (line 31 at move)
Status: explains
> the live feed shows it, filtered like everyone else's

### `function scrollIntoView` (lines 63-64 at move)
Status: explains
> Keep the newest message in view. A ref callback on the last message runs
> each time a new message becomes the last one.

## web/src/components/RoomList.jsx

### `let cached` / `function roomsFor` (lines 4-6 at move)
Status: explains
> Load now, and again after every join (member counts move). The list is a
> cached promise, read with use(): one request per user and join count, so
> a re-render doesn't fetch again, and another user never sees this one's.

## web/src/main.jsx

### `createRoot(...).render`, the `<Suspense>` around `<App />` (line 8 at move)
Status: explains
> App waits for "who am I?" before its first render.

## web/src/useUserNames.js

### `function useUserNames` (lines 4-5 at move)
Why moved: stale: the file was removed. Messages now carry `author_name`, so
the web app no longer looks names up one by one.
> Messages only carry the author's ID, so look names up once and remember
> them. Returns nameOf(id): the name if known, else the ID (and fetches it).

## web/src/roomFeed.js

### Top of the module (lines 1-4 at move)
Status: explains
> A room's live feed, kept outside React: this module owns the network work
> (joining, the EventSource, the history), and components read the result
> with useSyncExternalStore. The feed starts when the first component
> subscribes and stops when the last one leaves.

### `const feeds` (line 7 at move)
Status: explains
> room ID -> feed

### `function getRoomFeed` (lines 11-14 at move)
Status: explains
> getRoomFeed returns the feed for room, creating it the first time. on holds
> the app's callbacks: joined(), status(text), error(err). The ones given
> when the feed is created are kept; they only call React state setters,
> which never change.

### `function createFeed`, `const add` (line 35 at move)
Status: explains
> Add messages, skipping any we already have (by ID), oldest first.

### `function createFeed`, `async function start` (line 49 at move)
Status: explains
> 409 = already a member

### `function createFeed`, `async function start` (line 54 at move)
Status: explains
> Watch BEFORE loading the history, so nothing posted in between is lost.

### `function createFeed`, `function stop` (lines 69-70 at move)
Status: explains. Until 2026-11-26 this promise did not hold: a start()
still waiting on the history request kept going after stop() and put the
old messages back. stop() now bumps `run`, and start() checks it after
every wait.
> Stopping also forgets the messages, so whoever signs in next on this
> browser never sees the last person's rooms.
