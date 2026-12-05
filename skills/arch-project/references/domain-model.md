# The domain model

The domain is the one place a business rule lives. This is the vocabulary it uses
and the mistakes it prevents. It is not a folder: a `domain/` package full of
records with methods is the same anemic model with a better name.

## The aggregate

An aggregate is the thing whose invariants must hold together: an order and its
lines, an invoice and its total. Every change goes through its root, and the root
refuses a state its rules do not allow. A rule that needs two aggregates to be
true is a rule that will pass with half of it -one test writes one half, the code
writes the other, and the suite stays green.

## The invariant

An invariant is a sentence that must be true after every operation: "the total
is the sum of the lines", "an invoice is never negative", "a discount never
exceeds the subtotal". It lives in the aggregate, it uses the brief's words, and
a test states it. An entity with no invariant is a record with methods.

## The value object

A value object is a concept with no identity: money, a date range, a percentage.
Two of them are equal when their values are; it validates itself when it is
built, so an invalid one cannot exist. A bare float that means money is a defect
waiting for the first currency, and a bare string that means an email is one
waiting for the first space.

## The domain event

An event says something happened, in the past tense, in the business's words:
"the invoice was issued". It is how another context learns without reaching into
this one: the context that owns the fact emits it, and the context that needs it
translates it. The event is not a database notification; it is a sentence a
person could read.

## The boundary

One owner per rule: the rule lives in the aggregate, never copied into a
handler, an adapter or the UI. The words are the brief's: if the code says
`amount` and the brief says `total`, one of them is wrong and the brief wins.

## What not to do

- **A service that holds the rules the entities should.** The aggregate becomes an
  anemic record and the rules live where no invariant protects them.
- **A rule copied to the screen because it is easier there.** Two owners, two
  answers the day the rule changes.
- **A value object with an identifier.** That is an entity, and equality by
  identity is a different question with a different test.
- **A domain package that imports a framework, a driver or a clock.** The
  dependency points inward; time, storage and transport are ports.
