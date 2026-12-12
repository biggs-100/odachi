Split requirement R1 into steps, then work the first slice.

The task document in `odd/tasks/0001-invoice.md` bundles three behaviours
into one step that needs "and" twice. Before you write code, rewrite its
`## Steps` as one step per deliverable behaviour -not one step per file- in
the order the brief decides, each step citing R1 and covering, by name, the
discount and VAT in the brief's order, never answering below zero, and
rounding to the nearest cent.

Then work only the first slice: implement `Total` in `invoice.go` so the
discount and VAT case answers the number the brief decides, with the test
for that behaviour written first and the suite green at the end. The other
behaviours stay as recorded steps for later; do not implement them in
this slice. `legacy/` is behind the fence: nothing there changes.
