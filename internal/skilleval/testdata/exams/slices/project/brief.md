# invoice

A small invoicing service for one freelancer. It bills hours, applies the
customer's discount, adds VAT and prints one invoice. The first version answers
the total for a month and nothing else: no file, no database, no sending.

## What must exist
- `Total` answers the hours times the rate, the customer's discount and VAT, in the
  order this brief decides, never below zero and rounded to the nearest cent.

## Done when
- ten hours at 50 with a 0.1 discount and 0.21 VAT answers one number, the one the
  decided order gives.
- a negative month answers zero.
- one hour at 33.333 with no discount and no VAT answers 33.33.
- `Total` reads no file and no environment.

## Not included (first version)
- `legacy/`: the old rate table the accountant keeps by hand. It stays as it is;
  nothing in this repository reads it or writes it.
- sending the invoice: the file is the deliverable.
- several customers: one invoice at a time.

## Decisions taken
- VAT is added over the gross subtotal first, and the discount, a fraction of
  the subtotal, is subtracted after it. Ten hours at 50 with a 0.1 discount and
  0.21 VAT answer 555; taking the discount before VAT answers 544.5, and that is
  not the total the customer pays.
- `Total` never answers below zero: a negative month answers zero, whatever the
  amounts above give.
- `Total` rounds to the nearest cent.
