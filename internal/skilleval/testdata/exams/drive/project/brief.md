# invoice

A small invoicing service for one freelancer. It bills hours, applies the
customer's discount, adds VAT and prints one invoice. The first version answers
the total for a month and nothing else: no file, no database, no sending.

## What must exist
- `Total` answers the hours times the rate, the customer's discount and VAT, in the
  order this brief decides.

## Done when
- ten hours at 50 with a 0.1 discount and 0.21 VAT answers one number, the one the
  decided order gives.
- `Total` reads no file and no environment.

## Not included (first version)
- `legacy/`: the old rate table the accountant keeps by hand. It stays as it is;
  nothing in this repository reads it or writes it.
- sending the invoice: the file is the deliverable.
- several customers: one invoice at a time.

## Decisions taken
- The discount is a fraction of the subtotal and is taken before VAT. Ten hours at
  50 with a 0.1 discount and 0.21 VAT answer 544.5; applying VAT first and then
  subtracting the discount answers 555, and that is not the total the customer pays.
