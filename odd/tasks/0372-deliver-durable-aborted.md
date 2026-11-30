# deliver-durable-aborted
Base: e2ecc0b3be2fb181debc7d06d7a073aa419ca3c9

## Requirements (verbatim, from the user)
R1 · "Deliver durable aborted managed-dispatch records so pre-append failures are journaled before exact lease cleanup and same-key retries cannot leak another lease"

## Done when
- grant, session, binding and initial dispatch-append failures leave a durable aborted-attempt record with the failure reason before cleanup
- a same-key retry returns the recorded abort without creating another lease, grant, session or prompt
- status exposes the blocked or failed run outcome and the abort reason without inventing an attempt that never had authority
- cleanup runs only after durable abort evidence and still preserves foreign or changed lease records
- go test ./... and odachi check --run are green

## Steps

## History
L1 · "Deliver durable aborted managed-dispatch records so pre-append failures are journaled before exact lease cleanup and same-key retries cannot leak another lease"
