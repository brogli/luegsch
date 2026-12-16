# Merge Request Features

## Dashboard

- MR-1: The dashboard shows the MR lists stacked vertically, in config order. Each list is a table with the list's name and MR count in its header.
- MR-2: A list shows the open MRs of the polled repos that match all of its conditions.
- MR-3: Each row shows: title, repo, author, reviewers, approval count, unresolved thread count, pipeline status, last-updated time.
- MR-4: A draft MR is marked with a "draft" badge. Drafts are not filtered out unless a list says so.
- MR-5: Rows are sorted by last-updated time, newest first. There are no sort controls.
- MR-6: Clicking a row opens the MR in GitLab.
- MR-7: Rows show as soon as their repo has been polled. Loading never blocks or hides a list. Until every polled repo has been polled once, whether the poll succeeded or failed, the list's header shows that it is still loading.
- MR-8: A status line above the lists shows the latest event: discovering repos, polling a repo, or the last finished poll and how long ago it was. It unfolds into the polled repos, each marked as manually added or discovered, with its last poll time.
- MR-9: If no repo is manually added or discovered, the dashboard prompts the user to add one.
- MR-20: A button next to the settings button switches between light and dark theme. The theme starts as the browser's preference; a choice made with the button is remembered in the browser.

## Managing lists

- MR-10: Lists can be added, edited (name and conditions) and removed on the dashboard. Their order cannot be changed in the GUI.
- MR-11: In edit mode the conditions are edited in place, in the same chip form. Nothing is typed as a query, only a username. Clicking a condition's fact, its "is" or "is not", or its parameter changes that part. Conditions can be removed; conditions and condition groups can be added.
- MR-12: The app comes with the default lists below.
- MR-14: Under each list's name, its conditions are shown as chips joined by AND and OR. With several condition groups, each group of more than one condition is wrapped in brackets. A condition reads as its fact, "is" or "is not" ("≥" or "<" for a count), then its parameter. A fact without a parameter comes after its "is" or "is not", or "has" or "has no" where that reads better, e.g. "reviewer is me AND approved by is not me AND approvals < 2 AND is not draft AND has no unresolved thread". Colors set a condition's fact, negation and parameter apart.
- MR-15: An edit button next to a list's name and conditions switches them into edit mode. There the button becomes a save and a cancel button. Save applies the change; cancel discards it.
- MR-16: In edit mode a list can be removed. An add button below the lists adds a new list and opens it in edit mode.
- MR-18: Each list can be folded. A folded list still shows its header: name, MR count and loading state. Lists start unfolded; folding is not remembered.
- MR-19: In edit mode clicking an AND turns it into OR, which splits the group there. Clicking an OR turns it into AND, which merges the two groups next to it.
- MR-21: Switching a list into edit mode does not move its name, conditions or table. The name and the parts of each condition keep their place, size and look and become clickable; choices open in a popup. Only the controls that add a condition to a group or add a group may push later parts along.

## Settings

- MR-13: A settings dialog edits the manually added repos, the polling interval and the username. It does not edit lists.
- MR-17: A repo is added by pasting its GitLab URL. Any URL inside the repo works, e.g. an MR link. A URL on a host other than glab's default host is rejected.

## Conditions

- COND-1: A list's conditions are in disjunctive normal form: one or more condition groups joined by OR, each a sequence of conditions joined by AND. There is no deeper nesting.
- COND-2: A condition is one fact from the table below, with its parameter, optionally negated.
- COND-3: A user parameter (U) is "me", a GitLab username, or "anybody". With "anybody" the fact is true if it is true for at least one user.
- COND-4: System notes (e.g. "added 1 commit") are not comments.

| Fact                  | Parameter | True when                                                                                 |
| --------------------- | --------- | ----------------------------------------------------------------------------------------- |
| `author`              | U         | U opened the MR.                                                                          |
| `reviewer`            | U         | U is assigned as reviewer.                                                                |
| `approved_by`         | U         | U has approved the MR.                                                                    |
| `requested_changes_by` | U        | U's current review requests changes.                                                    |
| `approvals_at_least`  | N         | The MR has at least N approvals.                                                          |
| `has_unresolved_thread` | none    | At least one thread is unresolved.                                                        |
| `awaiting_reply_from` | U         | An unresolved thread exists in which U has commented and whose last comment is not by U.  |
| `mentioned`           | U         | A comment outside resolved threads mentions U, and U has not commented on the MR since.   |
| `draft`               | none      | The MR is a draft.                                                                        |
| `mergeable`           | none      | GitLab says the MR can be merged now.                                                     |

Examples:

- MRs where alice is reviewer and that have 2 approvals: `reviewer alice` AND `approvals_at_least 2`
- MRs opened by alice where nobody is reviewer: `author alice` AND NOT `reviewer anybody`
- MRs where alice commented and got a reply: `awaiting_reply_from alice`
- MRs waiting for alice, or opened by alice and drafts: `awaiting_reply_from alice` OR (`author alice` AND `draft`)

## Default lists

| Name                     | Conditions                                     |
| ------------------------ | ---------------------------------------------- |
| To review                | `reviewer me` AND NOT `approved_by me` AND NOT `requested_changes_by me` AND NOT `draft` |
| Awaiting my reply        | `awaiting_reply_from me` OR `mentioned me`     |
| My MRs with open threads | `author me` AND `has_unresolved_thread` AND NOT `draft` |
| Ready to merge           | `author me` AND `mergeable` AND NOT `has_unresolved_thread` |
| My drafts                | `author me` AND `draft`                        |
