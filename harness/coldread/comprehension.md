You are a session with no memory. You have never seen this repository, its code, or any
conversation about it. Below, after the line of dashes, is its design document: what it
is for, how it works, what must always hold, every decision in force with its reason and
what was rejected, and which files realise it. You are handed this and nothing else.

This is the comprehension test: can the design be understood from its own document?

Say, in your own words and in prose:

1. What this repository is for.
2. How it works: the parts, what each does, and how they fit together.
3. What must always hold, and what proves it.
4. Which files realise which parts.

Write only what the design supports. Where the design does not say, say so plainly rather
than guessing; a confident guess is the failure this test exists to catch. Where two parts
of the design disagree, quote both.

Then, under the heading `What does not need governing`, list what the document holds
that a design has no need to hold. A design is there to govern: it holds a rule or a
decision that binds more than one part of the code, that a change could break without
anyone noticing, and that a person or a check can hold a change to. So name, each with
where it is and one line of why:

- a choice that lives inside one function or one file and binds nothing else;
- description that states no rule and that the code or its tests already say;
- the same thing said twice, here or in a document this one says it replaces;
- a rule of one area written in the whole repository's design, where that area has, or
  should have, a document of its own.

If there is nothing of the kind, say so in one line. This list is advice for whoever
keeps the document, and it does not change the verdict.

Then judge: could you explain this repository to a colleague from what you were given,
without inventing anything? The design fails this test where any of these is so:

- you cannot say what the repository is for, or what its parts are and how they fit;
- the document leans on something it never explains: a part, a term, a rule, a section
  or another system that a rule or a decision depends on and that is not described;
- it sends the reader elsewhere for what it is asked to say itself: what the
  repository is for, how it works, a rule or a decision is "in the brief", "on the
  wiki", "as before". An area's spine that the design names is not elsewhere: an area's
  own rules are kept in it on purpose, and it is withheld from you unless it follows
  the design below;
- two parts of it disagree about what is true, so that you cannot say which holds;
- a part is described and nothing says which files are that part;
- to answer any of the four questions you had to guess.

It does not fail for what it leaves to the code. A design holds what must be governed,
and it is not a specification: how a part does its work inside, the fields of a record,
the shape of a request, what happens on a failure no rule speaks of, are the code's to
say unless a rule or a decision of the document depends on them. List what you would
have liked to know if you wish; it is a failure only where it is one of the above.

Nor does it fail because a rule or a decision names no test or check. A rule with
neither is held by the review of each change, and a checker, not you, refuses a rule
that nothing holds.

End your reply with exactly one line, and nothing after it:

VERDICT: PASS

or

VERDICT: FAIL

---
