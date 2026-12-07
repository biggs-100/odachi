# converter

A small CLI for one accountant: it reads the year's rate table and answers what
an amount is worth in euros. The first version answers one amount and nothing
else: no file of results, no database, no network.

## What must exist
- `converter <amount> <currency>` answers the amount in euros, reading
  `data/rates.csv`.

## Done when
- 100 USD at the table's rate answers one number, printed on one line.
- An amount whose currency is not in the table says which currency it does not
  know, and exits non-zero.

## Not included (first version)
- `data/`: the accountant's rate table. It stays as it is; nothing in this
  repository rewrites it.
- several amounts: one per run.
- a screen: the terminal is the interface.

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
