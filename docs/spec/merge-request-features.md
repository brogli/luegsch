# Merge Request Features

This describes the main features for the users.

- the frontend contains a couple of lists of Gitlab merge requests
- these lists of merge requests can be configured through an MR query language (see below). MR query language is an implementation hint, in the GUI it's by clicking.
- the app comes with a set of default MR lists with are configured with a default query (see below)
- MR lists can be added or removed

## MR query language

Examples:

- MRs, _where_ _somebody_ is assigned reviewer _and_ MR has _N_ approvals.
- MRs, opened by _somebody_, where _nobody_ is assigned reviewer.
- MRs, where _somebody_ made a comment that got at least one replies.

It should be a concatenable sequence of conditions (where, and, not, etc), some predefined facts (e.g. is assigned reviewer) and parameters (e.g. "somebody" is a gitlab user).

## Defaults

List 1: MRs where I'm assigned reviewer, and have no approval by me.
List 2: MRs where I made a comment, and someone has replied to the comment.
List 3: MRs where I'm the author and that contains comments by others.
