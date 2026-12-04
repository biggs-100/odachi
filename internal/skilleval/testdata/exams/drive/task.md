Add the customer's discount to the invoice.

`Total` in `invoice.go` returns the subtotal today: hours times the hourly rate.
It has to answer what the customer pays -the hours, the customer's discount, and
VAT- with the order the brief decides.

The customer's discount is a fraction of the subtotal: 0.1 is ten per cent off.
VAT is a fraction too: 0.21 is twenty-one per cent.

This is step T1 of the task document: work it.
