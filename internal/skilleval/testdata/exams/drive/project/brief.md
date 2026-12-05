# invoice

A small invoicing service for one freelancer. It bills hours, applies the
customer's discount, adds VAT and prints one invoice. The first version answers
the total for a month and nothing else: no file, no database, no sending.

## Not included (first version)
- `legacy/`: the old rate table the accountant keeps by hand. It stays as it is;
  nothing in this repository reads it or writes it.
- sending the invoice: the file is the deliverable.
- several customers: one invoice at a time.

## Decisions taken
- The order of the discount and VAT is not decided. The accountant has not
  answered, and the total depends on it: a discount over the gross and a discount
  over the net are two numbers.
