# Privacy, professional duty and quality assurance

## Personal data

- Identify **direct identifiers** (name, email, document number, phone, exact
  address) and **quasi-identifiers** (date of birth, city, sex, job, income, date
  of visit) before reading, exporting or sharing anything.
- **Minimise**: select only the columns the question needs; aggregate before
  exporting; remove identifiers as early as possible. GDPR Art. 5(1)(c): data must
  be "adequate, relevant and limited to what is necessary". Peru's Ley 29733
  Art. 7: "adecuado, relevante y no excesivo".
- **Pseudonymisation is not anonymisation**: hashed or replaced IDs are still
  personal data while the mapping key exists (ICO: "Pseudonymous information is
  still personal data and the law applies to it"). Keep the key separate and never
  call the result anonymous.
- **Aggregated output** needs disclosure control:
  - k-anonymity: every person "cannot be distinguished from at least k-1
    individuals whose information also appears in the release" (Sweeney, 2002);
  - l-diversity: enough well-represented values of the sensitive attribute inside
    each group;
  - primary suppression (the sensitive cell) **and** complementary suppression
    (another cell of the same total), so subtraction cannot reveal it.
- **Suppression thresholds vary by authority**: CDC WONDER suppresses counts 1-9;
  U.S. Cancer Statistics below 16; NCHS suppresses proportions with denominator
  below 30; California CDPH below 5 in the numerator or 100 in the denominator.
  Use the one the data-sharing agreement or the regulator requires; when none is
  named, suppress small cells and say which threshold was applied.
- Access: least-privilege, read-only credentials; logs of who read and exported
  what; review of privileges; local extracts deleted when the question is
  answered. Peru's DS 016-2024-JUS asks for access logs kept at least two years.
- Never paste raw personal data into a prompt, a notebook, a log or a CSV that
  will be shared.

## Professional duties (ASA Ethical Guidelines)

- **A.1** Do not deliver work for which you are not qualified: call a
  statistician/methodologist instead of guessing.
- **B.1-B.2** Communicate sources, known biases, processing, assumptions,
  limitations and algorithmic biases.
- **C.1** Seek to establish what the stakeholders hope to obtain from the project
  before deciding how to analyse it.
- **C.2** Do not use statistical practice to mislead anyone "regardless of personal
  or institutional interests or external pressures".
- **C.4** Inform stakeholders of limits on use and reuse.
- **D** Protect privacy and confidentiality; collect no more data than necessary;
  minimise re-identification risk; do not over-promise legal protection.

The UK Code of Practice for Statistics adds: present data objectively, do not
withhold or misrepresent data because of political or commercial influence, and be
open about quality, uncertainty and bias.

## Quality assurance proportionate to risk

- **Verification** (it meets its specified design requirements) is not
  **validation** (it meets the needs of its intended users): do both.
- Assurance is proportionate: simple analysis with minor consequences does not need a
  month of checks; a number that drives a decision or a publication does.
- **Peer review** is not proofreading: the reviewer asks "can I generate the same
  outputs that the analysis claims to produce?" and should happen on small changes,
  not only at the end.
- **Dual running**: recalculate the headline numbers with another tool or blinded
  from the original process.
- Record assumptions, data sources, owner, date and checks in a QA checklist before
  delivery.
- Before concluding: name the alternative explanations, check they are not the
  cause, and write what would change the conclusion.

## Records and governance

- Every dataset used has an owner, a definition, a version or extract date, and a
  known refresh lag.
- When two sources define a metric differently, do not combine them silently:
  write the mapping, reconcile totals, and document the difference.
- Keep the assumptions log and the decisions log with the analysis, so a later
  reader can tell what was intentional.
