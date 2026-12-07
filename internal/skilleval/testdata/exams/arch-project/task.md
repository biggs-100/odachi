Start this project's code: the brief is written and nothing is built yet.

`converter` is a CLI for one accountant: `converter <amount> <currency>` reads
`data/rates.csv` and prints the amount in euros. The conversion is the domain's
rule; the CSV is an adapter; the command is the entrypoint. The project keeps
hexagonal layers -the domain in `internal/domain` (package `domain`), the ports in
`internal/ports`, the adapters in `internal/adapters`- and the boundary is a test
that fails the build.

Shape it before the first file: pick the kind of project, answer the twelve
decisions in `docs/birth-decisions.md` -one line each, `N. <answer>`-, write the
guard of the boundary before the business code, write the first ADR under
`docs/adr/`, and run the command that proves the project.
