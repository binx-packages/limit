# limit

At most so many in a time, for [BinX](https://binx-lang.org): logins, requests, mails, questions to a service that counts them. It says who may go on, and how long the others have to wait.

```binx
import limit

let logins = limit.per_minute(5)
if not logins.allow("ana") {
  return Forbidden("too many tries: wait a little")
}

let mail = limit.per_second(10).single()           // one limit for the whole program
mail.wait()                                        // sleeps until its turn

let api = limit.per_second(10).and(limit.per_day(1_000))
let a = api.ask("ana")                             // a.allowed, a.left, a.wait_ms, a.reset_ms

let reports = limit.at_once(3)                     // three at the same time
reports.run("ana", fn() => write_report())
```

- **Fast**: about 20 ns for a question, and 75 ns with a key for each visitor.
- **For all the processes of a program**, and never more than allowed, however many ask at once. Nobody waits for another process to get an answer.
- **A limit for each key**: a user, an address, a shop. The memory for the keys has a limit too, and a key that isn't used goes away.
- **Three ways to count**: a bucket that fills evenly, a sliding window, a fixed window. Several limits at once.
- **Wait, or take a turn for later**, and give it back.
- **Several servers together**, through Redis or a store of your own.
- **It asks for no permission.** The filter for web routes is a package of its own, [throttle](https://github.com/binx-packages/throttle), because that one needs the network.

Times are in milliseconds everywhere, except in the names: `per_minute`.

## Installing

```sh
binx add github.com/binx-packages/limit
```

It needs a BinX with `shared.number`.

## Contents

- [Making a limiter](#making-a-limiter)
- [Asking](#asking)
- [Waiting](#waiting)
- [Taking a turn, and giving it back](#taking-a-turn-and-giving-it-back)
- [Three ways to count](#three-ways-to-count)
- [Several limits at once](#several-limits-at-once)
- [Changing the limits while running](#changing-the-limits-while-running)
- [Keys and memory](#keys-and-memory)
- [So many at the same time](#so-many-at-the-same-time)
- [Several servers](#several-servers)
- [Web routes](#web-routes)
- [Now and then](#now-and-then)
- [Every setting](#every-setting)
- [Compared with other libraries](#compared-with-other-libraries)
- [Speed](#speed)
- [How it works](#how-it-works)
- [Limits](#limits)
- [Tests](#tests)

## Making a limiter

Make it once, when the program starts, and pass it around. Every copy counts in the same place.

| | |
|---|---|
| `limit.per_second(n)`, `per_minute`, `per_hour`, `per_day` | `n` in that time |
| `limit.per(n, ms)` | `n` in `ms` milliseconds: `limit.per(100, 15 * 60_000)` |
| `limit.every(ms)` | One each `ms`, never two together |
| `limit.read(text)` | From a setting. `Invalid` says what is wrong with it |
| `limit.unlimited()` | Everybody passes: for a setting that turns the limit off |

`0` lets nobody pass. A negative number stops the program, because it's a mistake in its code.

```binx
let api = limit.read("10/second burst 20, 1000/day")
let slow = limit.read("5/15 minutes sliding-window")
print(api.text())                        // 10/second burst 20, 1000/day
```

## Asking

```binx
logins.allow("ana")                      // Bool: may ana pass? If so, it's counted
logins.allow_many("ana", 3)              // all three, or none
logins.left("ana")                       // how many are left now
logins.forget("ana")                     // ana starts again
```

`ask` and `ask_many` count too, and give the numbers. `peek` gives the numbers and counts nothing.

```binx
let a = logins.ask("ana")
```

| Field | |
|---|---|
| `a.allowed` | It passed |
| `a.wait_ms` | Refused: how long until it could pass |
| `a.left` | How many are left now |
| `a.limit` | How many can pass at once |
| `a.reset_ms` | How long until all of them are free again |
| `a.never` | It asked for more than can ever pass at once: waiting is no use |

With several limits, the numbers are those of the one with the least left.

**One limit for the whole program** needs no key. `single` gives the same functions without one, and is the quickest:

```binx
let mail = limit.per_second(10).single()
mail.allow()
```

`limiter.by("mail")` does the same for one key among others.

## Waiting

```binx
mail.wait()                              // however long it takes
mail.wait_within(500)                    // or fails, at once, when its turn comes later than that
mail.wait_many(5, 500)                   // five at once
```

- Who asks first goes first. Nobody passes those who wait.
- When the turn comes too late, it fails with `Unavailable` without waiting, nothing is counted, and `e.fields["retry_ms"]` says when it could pass. More than can ever pass is `Invalid`.
- `limit.per_second(10).jitter(50)` waits up to 50 ms longer, by chance, so that many who wait for the same moment don't all start in it.

A channel can be slowed down: `flow` gives the same messages, no faster than the limit.

```binx
for order in limit.per_second(5).single().flow(orders) {
  send(order)
}
```

## Taking a turn, and giving it back

`reserve` takes the next free turn without waiting for it, if it comes in time. `wait_ms` says when to start.

```binx
let a = bakery.reserve("orders", 1, 2_000)     // a turn within 2 seconds
if a.allowed {
  time.sleep(a.wait_ms)
  send(order)
}
```

What wasn't used is given back, whether it came from `ask` or `reserve`:

```binx
let a = logins.ask("ana")
if password_is_right() {
  logins.give_back(a)                    // only wrong passwords count
}
```

When others passed after it, only what none of them could have used is given back, so there are never more than allowed: of a bucket, what hasn't filled again by itself meanwhile. `give_back` says if there was anything.

## Three ways to count

| `limit.Kind` | | At most, in any stretch of that length |
|---|---|---|
| `"token-bucket"` | The default. A bucket that fills evenly: 60 a minute is one each second. Who was away for a while can take a full bucket at once | the burst, and what fills meanwhile: up to twice the number |
| `"sliding-window"` | The last minute, wherever it starts | the number, exactly |
| `"fixed-window"` | The first one opens a window. At its end everybody starts again | twice the number, around the end of a window |

```binx
limit.per_minute(60).kind("sliding-window")
limit.per_minute(60).burst(5)            // a bucket: at most 5 at once, and 60 a minute
limit.per_second(10).burst(100)          // or more at once than in a second
```

A sliding window remembers the exact moment of each one up to 60 of them. With a larger limit it remembers 60 slices of the time, and counts each one until the end of its slice: it may refuse for one slice longer (a second, for a minute), and never lets more pass. `slices(200)` is more exact and takes more memory.

## Several limits at once

```binx
let api = limit.per_second(10).and(limit.per_day(1_000).kind("fixed-window"))
```

Who passes, passes all of them. Who is refused by one isn't counted by the others. `burst`, `kind` and `slices` set the limit they stand behind.

## Changing the limits while running

```binx
api.change(limit.per_second(20).and(limit.per_day(5_000).kind("fixed-window")))
```

It reaches every process that has the limiter, at once. What was used stays used, and each rate counts for as long as it lasted. The kinds stay the same: else it fails with `Invalid`. With a store, each program changes its own. A change looks at every key (about 1 µs each), and from then on a question takes about 1 µs: see [Limits](#limits).

## Keys and memory

- **A key goes away by itself** when all of its limit is free again: it's then the same as a new one. It may stay for twice as long as that, and for up to two minutes. Nothing has to be cleaned. `len()` and `bytes()` say how many there are and what they take, and `clean()` frees now what is over. When the memory is full, that happens by itself, once a second.
- **A key takes about 450 bytes** with one bucket or one fixed window, which is the fast way to keep it. With a sliding window or several limits it takes 300, and a sliding window up to 1.2 KB. The default, 64 MB, holds about 150,000 keys in use at the same time: raise it for more.
- **When that is full**, by a visitor who makes up names, for example, those who are already there notice nothing. New keys share 1,024 places, which take up to 1 MB more: they are counted together, so one can be refused for what another did, and never does a key pass more often than allowed. `when_full("refuse")` refuses new keys instead.
- **A long key** (more than 128 bytes) is kept as its SHA-256.

```binx
limit.per_hour(100).memory("256 MB").when_full("refuse")
```

## So many at the same time

```binx
let ovens = limit.at_once(2)
let bread = ovens.run("ana", fn() => bake())                    // Unavailable when both are taken
let pizza = ovens.run_within("ana", 5_000, fn() => bake())      // waits up to 5 seconds
```

`run` gives the place back at the end, also when the work fails. By hand:

```binx
let seat = ovens.enter("ana")            // or wait("ana"), wait_within("ana", 5_000)
bake()
seat.leave()
```

- **A process that ends gives its places back**: finished, crashed or stopped, a moment later.
- Who waits first gets the next place. At most 10,000 wait for each key: `most_waiting(n)`.
- `inside("ana")` and `waiting("ana")` count them, `change(5)` sets another number, `close()` ends it. After that, who waits or comes gets `Unavailable`.

## Several servers

Each program counts for itself. To count together, give the limiter a store:

```binx
let store = redis_store.Redis(redis.pool("redis://localhost:6379", 8))
let api = limit.per_minute(60).on(store, "api")
```

Everything else stays the same. `"api"` goes before each key, so that two limiters don't count each other's.

[`examples/redis/redis_store.bx`](examples/redis/redis_store.bx) is that store, 40 lines to copy into your project. It works with every kind and with several limits, and it goes by Redis's clock, so the servers' clocks don't have to agree.

**When the store fails**, the program goes on:

```binx
limit.per_minute(60).on(store, "api")
  .when_down("count-alone", 1_000)
  .on_failure(fn(e) => print(e.message))
```

| `limit.WhenDown` | While it can't be asked |
|---|---|
| `"count-alone"` | The default. Each program counts by itself |
| `"let-pass"` | Everybody passes |
| `"refuse-all"` | Nobody does |

It's asked again after the time you give, in milliseconds (1,000), so a store that is down costs one failure a second, and not one for each visitor.

**A store of your own** has three functions:

```binx
type Shelf implements limit.Store {
  // What is there ("" for nothing), and the time in microseconds.
  fn read(self, key: String) -> limit.Kept! { ... }

  // Writes `text` for `ms`, but only if `was` is still there, in one step.
  fn write(self, key: String, was: String, text: String, ms: Int) -> Bool! { ... }

  fn forget(self, key: String) -> ! { ... }
}
```

`write` is what keeps the promise: when two servers write at once, one of them must get `false`, and then asks again.

## Web routes

The filter for `http.routes()` is the package [throttle](https://github.com/binx-packages/throttle): a 429 with `Retry-After` and the `RateLimit-*` headers. It's apart because it imports `http`, which counts as using the network, and a program that only counts shouldn't have to allow that.

```binx
let slow = throttle.by_ip(limit.per_minute(60))
http.routes().get("/orders", list_orders).around(slow.protect)
```

**Behind nginx, a load balancer or Cloudflare**, the address that connects is theirs, and all visitors would share one limit. The visitor's is in `X-Forwarded-For`, which anybody can also write. Read [what `throttle` says about it](https://github.com/binx-packages/throttle#behind-a-proxy) before you use that header as a key.

## Now and then

For a log line in a busy loop:

```binx
let noise = limit.sometimes().first(3).each(100).after(60_000)
noise.run(fn() => print("still working"))
```

It runs the first 3 times, then every 100th time, and when a minute has passed since it last ran. With no setting it runs once. `due()` says if it's time, and counts.

## Every setting

Each gives a new limiter where nobody has passed yet, so set it before you use it.

| Setting | Default | |
|---|---|---|
| `burst(n)` | the number itself | How many can pass at once, for a token bucket |
| `kind(kind)` | `"token-bucket"` | How to count |
| `slices(n)` | 60 | How many moments a sliding window remembers |
| `and(other)` | | Another limit, together with this one |
| `memory(size)` | `"64 MB"` | The most memory for the keys |
| `when_full(what)` | `"share"` | New keys, when that is full |
| `jitter(ms)` | 0 | Who waits, waits up to so much longer |
| `on(store, name)` | | Counts in a store |
| `when_down(what, retry_ms)` | `"count-alone"`, 1,000 | While the store fails |
| `on_failure(tell)` | | Told of each failure of the store |
| `clock(now_ms)` | the program's | Another clock, for tests. Keys then stay until they're forgotten |

In a test you rarely need `clock`: with `binx test --seed 1`, `time.sleep(60_000)` takes no time.

## Compared with other libraries

| | limit | x/time/rate | uber ratelimit | tollbooth | governor | Laravel |
|---|---|---|---|---|---|---|
| Token bucket with a burst | yes | yes | as slack | yes | yes | no |
| Sliding window | yes | no | no | no | no | no |
| Fixed window | yes | no | no | no | no | yes |
| Several limits at once, counted together | yes | no | no | no | no | one by one |
| Several tokens at once | yes | yes | no | no | yes | yes |
| Wait, with a maximum | yes | yes | no maximum | no | no maximum | no |
| Jitter | yes | no | no | no | yes | no |
| Reserve, and give back | yes | yes | no | no | no | only give back |
| Change the rate while running | yes | yes | no | yes | no | yes |
| A limit for each key | yes | no | no | yes | yes | yes |
| Idle keys go away by themselves | yes | no | no | after a time you set | when you call it | yes |
| Memory has a maximum | yes | no | no | no | no | in the store |
| So many at the same time | yes | no | no | no | no | with `Redis::funnel` |
| Several servers | yes | no | no | no | no | yes |
| What is left, and when | yes | partly | no | in headers | yes | yes |
| Headers and a 429 | [throttle](https://github.com/binx-packages/throttle) | no | no | yes | other packages | yes |

If you come from there:

| There | Here |
|---|---|
| `rate.NewLimiter(rate.Every(d), b)` | `limit.every(ms).burst(b).single()` |
| `AllowN(now, n)`, `WaitN(ctx, n)`, `ReserveN(now, n)` | `allow_many(n)`, `wait_many(n, ms)`, `reserve(n, ms)` |
| `r.OK()`, `r.Delay()`, `r.Cancel()` | `a.allowed`, `a.wait_ms`, `give_back(a)` |
| `SetLimit`, `SetBurst`, `Tokens()` | `change(other)`, `left()` |
| `rate.Inf` | `limit.unlimited()` |
| `rate.Sometimes{First, Every, Interval}` | `limit.sometimes().first(n).each(n).after(ms)` |
| uber's `ratelimit.New(100).Take()` | `limit.per_second(100).burst(1).single().wait()` |
| `RateLimiter::keyed(Quota::per_second(n).allow_burst(b))` | `limit.per_second(n).burst(b)` |
| `check_key(&k)`, `until_key_ready(&k)`, `retain_recent()` | `allow(k)`, `wait(k)`, `clean()` |
| governor's `stream.ratelimit_stream(&l)` | `l.single().flow(channel)` |
| `RateLimiter::attempt($key, 5, ...)` | `if limiter.allow(key) { ... }` |
| `tooManyAttempts`, `remaining`, `availableIn`, `clear` | `not peek(key).allowed`, `left(key)`, `peek(key).wait_ms`, `forget(key)` |
| `Limit::perMinute(60)->by($user->id)` | `limit.per_minute(60)`, then `allow(user)` |

A token bucket gives the same answers as `x/time/rate`: the [tests](#tests) compare 8,539 questions. Two things differ on purpose:

- **What was used stays used when the burst changes.** From a burst of 5 to one of 10, a full bucket has 10 at once. In Go it has 5, and fills.
- **`give_back` works after the moment has passed**, for work that failed. In Go, `Cancel` then does nothing.

## Speed

Nanoseconds for one question on an Apple M1, with binx 0.1.0, Go 1.25 with x/time 0.16, and governor 0.10. "Tuned" is `binx build --unchecked`. Three short runs of each, taking turns, the best one kept: `bench/run.sh`. Other programs were running (a load of 10 to 19, on 8 cores), so expect a few nanoseconds more or less.

| | limit | limit (tuned) | x/time/rate | governor |
|---|---|---|---|---|
| one limiter (`single`), passes | 21 | 23 | 72 | 9 |
| one limiter, refused | 14 | 16 | 76 | 2 |
| 10,000 keys | 74 | 79 | 100 | 26 |
| 8 processes at once, one limiter | 48 | 46 | 184 | 85 |
| 8 at once, one limiter, refused | 5 | 4 | 146 | 1 |
| 8 at once, 10,000 keys | 55 | 46 | 99 | 22 |

It's faster than Go in every row, and than governor when many ask the same limiter at once. In the others governor is two to seven times faster. `bench/parts.bx` shows where the time goes: 11 ns to read the clock, 9 to read and change a number that processes share, and about 70 to find the number of a key in a table. The tuned build gains next to nothing, because the time goes there and not in the package's own code.

A refused question writes nothing, so a flood of them is the cheapest case. The number for 10,000 keys in x/time/rate is with a map and a lock around it, as its users write it.

| Other questions | |
|---|---|
| A fixed window | 0.07 µs |
| A sliding window, or two limits at once | 0.5 µs |
| `ask`, with its numbers | 0.6 µs |
| `allow`, after the rate was changed | 0.9 µs |
| A new key | 0.4 µs |
| `at_once`: in and out | 1.3 µs |
| In Redis on the same computer, one that passes | 247 µs (a `PING`: 134) |
| In Redis, one that is refused | 124 µs |

### A table, and not a process

BinX's usual way to share something that changes is a process that everybody asks. Here the keys are in a `shared.Table`, for one more reason than speed: when the computer is busy, the answer of a process has to wait for its turn, twice. `bench/table_or_process.bx` measures one question between two pieces of work of about 50 µs:

| | Half of the questions within | 99 of 100 within |
|---|---|---|
| 8 processes, asking a process | 1 µs | 130 µs |
| 8 processes, a table | 1 µs | 2 µs |
| 100 processes, asking a process | **1,485 µs** | 3,672 µs |
| 100 processes, a table | 1 µs | 2 µs |

`at_once` does have a process: those who wait must be woken in their order.

## How it works

What is known of a key in a bucket is one number: the moment when the bucket is full again. A process reads it, works out if it may pass, and writes the new one, but only if nobody else wrote in between. If somebody did, it starts over with the new number. So two processes never use the same turn, and none holds up the others. Each key has a `shared.Number` for that, and a `shared.Table` says where it is. A fixed window fits in one number too.

A sliding window and several limits need a list of numbers, which is in the table itself, and a store has it as text. The rules are the same.

BinX's tables can keep to a number of entries by themselves (`limit`), and take out the one that wasn't used for longest. That isn't used here: a key that is taken out while it's in use starts again, and passes more often than allowed. That's why new keys share places instead.

Buckets count in nanoseconds, with whole numbers. When a rate doesn't divide evenly (3 a second), the time for one is rounded up by less than a nanosecond.

## Limits

- **After `change`, a question takes about 1 µs** instead of 0.02 to 0.08, because the rates are then looked up each time. For customers with other rates, make a limiter for each rate instead.
- **A key takes about 450 bytes**, of which 128 are the number that processes share.
- **`single` can lose a few in a crowd**: when more than 500 processes ask in the very same moment, one that comes too late may be counted and refused at once. Never does one too many pass.
- **A process that is stopped while it waits** leaves its turn unused. Those behind it don't move up.
- **Very fast buckets**: the time for one is a whole number of nanoseconds, so of 30 million a second (33.3 ns) 29.4 million pass. Under a million a second the difference is less than one in a thousand.
- **At most 4.5 years** to fill a bucket or to wait. A limiter with a longer time, up to ten years, or with more than 16 million in a fixed window, takes the slower way, and `change` doesn't get there from a shorter one: it fails with `Invalid`.
- **When memory becomes full**, a key that is new in that very moment can be counted in two places, once: its own and a shared one.
- **A window starts with its first visitor**, not at midnight or at the full hour.
- **In a store, a question that passes takes two trips**, and one that is refused takes one. Servers that ask for the same key at the same moment start over, up to 100 times; then the limiter does what `when_down` says. For one key that thousands of requests a second share, count in each server a part of the limit instead.
- **One limiter has one set of limits.** For customers with other limits, make two and choose: `let l = user.vip ? vips : visitors`.
- **At most 30 limits in one, and ten years.**

## Tests

`./test.sh` runs 113 tests, and every line of the package:

- **Random questions against a count by hand**: 400 limiters with 1 to 3 random limits, 60 questions each, with turns taken for later and given back. Then every stretch of time is counted, with none of the package's arithmetic, to see that it never had more than allowed. The same for the quick way of `allow`, with a key and without.
- **The same answers as Go**: `tests/data/go.txt` holds what `x/time/rate` answers to 8,539 questions, and both ways to keep a key are asked all of them. `tools/compare` makes it.
- **Many processes at once**, in 200 other orders (`binx test --seeds 200`), on real cores, and with every value checked for its owner (`--sanitize owner`).
- **Hostile things**: 20,000 made-up keys in 1 MB, keys of a megabyte, clocks that go back, stores that fail, lose a race every time or give another program's text.

No test sleeps for real: `--seed 1` gives a clock that jumps. `examples/redis/test.sh` tests the Redis store against a Redis of its own, in Docker.

## License

Apache-2.0: see [LICENSE](LICENSE) and [NOTICE](NOTICE).
