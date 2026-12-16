# Glossary

The ubiquitous language of luegsch. Spec, code, API and UI use these terms and avoid the listed alternatives.

## Repos

**Repo**:
A GitLab project whose open MRs luegsch can show.
_Avoid_: project, repository

**Manually added repo**:
A repo the user added by URL. Only these are stored in the config.
_Avoid_: configured repo

**Discovered repo**:
A repo found by discovery.
_Avoid_: auto repo, inferred repo

**Polled repos**:
The manually added repos plus the discovered repos.
_Avoid_: configured repos, watched repos

**Discovery**:
Finding the repos that hold an open MR "me" authored, is assigned to or reviews.
_Avoid_: inference, auto-detection

**Poll**:
Fetching all open MRs of one repo, with what the facts and the row need.
_Avoid_: sync, refresh

**Polling interval**:
The time in which every polled repo is polled once.

**Snapshot**:
The in-memory state of all open MRs of the polled repos.
_Avoid_: cache, store

## Merge requests

**MR**:
A GitLab merge request. Only open MRs are shown.
_Avoid_: PR, pull request

**Draft**:
An MR marked as not ready.
_Avoid_: WIP

**Reviewer**:
A user assigned to review an MR.

**Requested changes**:
A reviewer's current review asks for changes before approving.
_Avoid_: declined, rejected

**Mergeable**:
An MR GitLab would merge right now, with every merge check passing.
_Avoid_: ready, approved

**Approval**:
A user's approval of an MR.

**Thread**:
A discussion on an MR, resolved or unresolved.
_Avoid_: discussion, note

**Mention**:
An `@username` in a comment.
_Avoid_: tag, ping

**To-do**:
An entry in a user's GitLab to-do list, e.g. from a mention or a review request.
_Avoid_: todo, task, notification

**Comment**:
A user's entry in a thread. System notes are not comments.
_Avoid_: note, reply

## Lists

**List**:
A named set of condition groups, and the MRs that match at least one of them.
_Avoid_: filter, view, query

**Condition**:
A fact with its parameter, optionally negated.
_Avoid_: rule, filter

**Condition group**:
Conditions joined by AND. A list's condition groups are joined by OR.
_Avoid_: group (a GitLab group), clause

**Fact**:
A true-or-false property of an MR, such as `reviewer` or `draft`.
_Avoid_: predicate, criterion

**Me**:
The configured username, or glab's authenticated user if none is set.
_Avoid_: current user, self

**Anybody**:
A user parameter that makes a fact true if it holds for at least one user.
_Avoid_: any, someone

## UI

**Dashboard**:
The UI luegsch serves, showing the lists.
_Avoid_: page, home

**Row**:
One MR in a list.

**Settings**:
The dialog that edits the manually added repos, the polling interval and the username.

**Status line**:
The line above the lists showing the latest polling or discovery event.
_Avoid_: status bar, activity

**Banner**:
A notice at the top of the dashboard naming a problem.
_Avoid_: toast, alert
