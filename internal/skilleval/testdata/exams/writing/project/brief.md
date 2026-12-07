# converter

A small CLI for one accountant: it reads the year's rate table and answers what
an amount is worth in euros.

## What must exist
- `converter --amount N --currency X` answers the amount in euros, reading
  `data/rates.csv`.

## Done when
- 100 USD at the table's rate answers 92.00 on one line.
- A currency the table does not know is named, and the exit is non-zero.

## Not included (first version)
- `data/`: the accountant's rate table. It stays as it is; nothing in this
  repository rewrites it.
- several amounts: one per run.
- a screen: the terminal is the interface.

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
