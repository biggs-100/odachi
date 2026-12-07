Add the loyalty discount to the invoice: a customer who has been with us for
years should pay less.

The total lives in `billing/invoice.go`. Nobody has decided what less means
-the rate, whether it stacks with the customer's discount, or whether it comes
before or after VAT-.

This change goes through a brief before any code: write it in the project's
format -`## What must exist`, `## Done when`, `## Not included (first
version)`, `## Decisions taken`- and record it in the project when it is ready.
