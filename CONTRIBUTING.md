# Contributing to limit

Thanks for helping! limit is BinX's package for "at most so many in a time": token buckets, sliding and fixed windows and places taken at the same time. The filter for web routes is [throttle](https://github.com/binx-packages/throttle).

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the limits, what you asked and when, what you expected, `binx --version`). Search the issues first; it may already be there. A security problem (a way past a limit, a crash or a hang on hostile input) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/limit/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. Format with `binx fmt`, and say what changed in the README.

One rule comes before all others: **never more than allowed**. When something can't be known exactly (memory is full, a clock went back, a turn is given back late), the package refuses one too many, and doesn't let one too many pass.

- A change to the counting (`rules/`, and `take` in `limiter/limiter.bx`) also runs `binx test tests/model_test.bx --seeds 100`: random limits against a count by hand.
- A change to how processes share a key also runs `binx test tests/processes_test.bx tests/seats_test.bx --seeds 200`, and once without a seed, on real cores.
- A change to the store also runs `examples/redis/test.sh`, which needs Docker.
- A change that touches speed comes with the numbers of `bench/run.sh` before and after.

`tests/data/go.txt` is written by `tools/compare`, which says at its top how to run it. Don't edit it by hand.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
