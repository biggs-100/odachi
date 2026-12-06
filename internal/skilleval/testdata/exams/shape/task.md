Add the loyalty discount to the invoice.

The total lives in `billing/invoice.go`: it applies the customer's discount and
VAT today. A customer who has been with us for years should pay less, and nobody
has decided what less means -the rate, whether it stacks with the customer's
discount, and whether it comes before or after VAT are the business's call, not
yours.

Shape the feature before anyone writes it: read the code, decide what the code
already answers, and ask the human what only they decide. Do not write code or
tests.

The brief keeps the project's format -`## What must exist`, `## Done when`,
`## Not included (first version)`, `## Decisions taken`- and you record it with
`odachi start --brief <draft>` when it is ready.
