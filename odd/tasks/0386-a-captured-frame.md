# a-captured-frame
Base: 8e50f2d7a4e41d8a14bc2d20822a75138188c07e
Light: yes

## Requirements (verbatim, from the user)
R1 · "a captured frame ends with the footer, and a screen that probes the host is answered by the test instead of the machine"

## Done when

## Steps
- [x] T1 · a captured frame ends with the footer, and a screen that probes the host is answered by the test instead of the machine   R1 · tree:f861be66a763f2aff2245f59b1f274a4ff488d48

## History
L1 · "a captured frame ends with the footer, and a screen that probes the host is answered by the test instead of the machine"
L2 · OFICIO · "A TUI golden reads the model's view and the host's answer arrives as the message the runtime delivers" (porque bubbletea repaints only the lines that changed, so the stream's tail is not a frame, and a test that waits for the machine measures the renderer's timing instead of what the screen says)
