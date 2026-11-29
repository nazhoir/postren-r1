# Templates

## Contents
1. Task Brief (Orchestrator)
2. Coverage Matrix
3. Subagent Brief
4. Subagent report format
5. SHARED_CONTEXT.md
6. Final report

---

## 1. Task Brief (Orchestrator)

```
GOAL          : <desired end result, 1–2 sentences>
DELIVERABLES  : <list of concrete artifacts>
CONSTRAINTS   : <technology, style, time, things that must not change>
CURRENT STATE : <what already exists; inspection results>
RISKS         : <what could go wrong / ambiguities>
ASSUMPTIONS   : <assumptions you made in order to proceed>
SKILLS FOUND  : <Skill Inventory: name | scope (project/global/built-in) | purpose | path>
```

## 2. Coverage Matrix

Rows = capabilities; columns = roles. The examples below show software, writing, and testing; build yours from the task's actual domain. Fill **O** (owner), **C** (consumer/depends on), **V** (verifier). Each row needs exactly one O and at least one V.

| Capability / Artifact | Analyst | Database | Backend | Frontend | QA | Reviewer |
|---|---|---|---|---|---|---|
| Acceptance criteria | O | | | | C | C |
| `wishlist` table schema | C | O | C | | V | V |
| `/wishlist` endpoint | | C | O | C | V | V |
| Wishlist page | | | C | O | V | V |

Writing example (whitepaper):

| Capability / Artifact | Strategist | Researcher | Writer A | Writer B | Fact-Checker | Editor |
|---|---|---|---|---|---|---|
| Audience, argument, style guide | O | | C | C | | V |
| Source pack and statistics | | O | C | C | V | |
| Sections 1–3 draft | C | C | O | | V | V |
| Sections 4–6 draft | C | C | | O | V | V |
| Whole-document flow and consistency | | | C | C | | O |

Testing example (checkout flow):

| Capability / Artifact | Test Strategist | Case Designer | Executor | Exploratory | Triage |
|---|---|---|---|---|---|
| Scope and risk list | O | C | | C | |
| Test cases | C | O | C | | V |
| Execution results | | C | O | | V |
| Unscripted findings | | | | O | V |
| Bug reports and severity | | | C | C | O |

Check before spawning:
- [ ] Every row has exactly one **O** (no gaps, no double owners)
- [ ] Every row has at least one **V** who is not its **O**
- [ ] Every column has at least one **O** (otherwise that role isn't needed)
- [ ] Every join between roles (**C** ↔ **O**) has a written contract

## 3. Subagent Brief

```
ROLE        : <role name>
MANDATE     : <one sentence: what you are accountable for>

CONTEXT     : <summary of Task Brief + why this work exists;
               the subagent can't see the conversation, so write it all down>

SCOPE
  May change   : <files/directories/sections you own>
  May not      : <areas owned by other roles; if changes are needed there,
                  report them as requests, don't change them yourself>

INPUT       : <paths/documents/other roles' results to read first>
CONTRACT    : <what you must agree with other roles, per domain:
               API schema / data types / naming (software);
               style guide / terminology / citation format (writing);
               test case format / severity scale (testing);
               schema / units / definitions (data).
               Include the content or its path>

SKILLS      : <skills to read BEFORE starting, one per line:
               name — path — why it applies to your task;
               follow them unless they conflict with the user's
               instructions or the contract>

OUTPUT      : <artifacts to produce + where>
DONE WHEN   : <objective, checkable criteria>
LIMITS      : <e.g. don't spawn other subagents; don't add new
               dependencies without reporting>

REPORT BACK : follow the format below.
```

Tip: list skills with the reason they apply ("project-api-style: your endpoints must follow it"), and give the reason behind each limit ("don't touch `auth/`, the Security Agent is working there") so the subagent can make sensible calls in unforeseen cases.

## 4. Subagent report format

```
STATUS        : DONE | DONE_WITH_CONCERNS | BLOCKED
SUMMARY       : <what was done, 2–4 sentences>
FILES         : <created / changed, with paths>
SKILLS USED   : <skills actually read and followed; any guidance not followed + why>
DECISIONS     : <important decisions + reasons>
EVIDENCE      : <commands run and their actual results;
                 write "not run" if that's the case>
CONTRACT CHANGES : <yes/no; if yes, detail them (also style/format/schema changes)>
REQUESTS TO OTHER ROLES : <things needing action from others>
RISKS / LIMITATIONS     : <what is untested or assumed>
```

If `EVIDENCE` is empty for a claim that something "works", the Orchestrator treats it as unverified.

## 5. SHARED_CONTEXT.md

One file that every subagent reads before working, updated by the Orchestrator (or the owner of the relevant section).

```markdown
# Shared Context: <task name>

## Goal & Acceptance Criteria
- ...

## Team & Ownership
| Role | Owns | Status |
|---|---|---|

## Contract (single source of truth)
<API schema, data shapes, naming; or style guide, terminology, test case format, severity scale, definitions>

## Decisions
- [date/wave] <decision> — reason — decided by

## Contract changes (no silent changes)
- ...

## Open issues
- ...
```

## 6. Final report

```markdown
# Orchestrator Report

**Status: COMPLETED | PARTIALLY COMPLETED | BLOCKED | NEEDS REVIEW**
**Execution mode:** real subagents | role simulation (state which)

## Requirement summary & scope
## Team formed
| Role | Why formed | Artifacts |
Roles deliberately not formed: <role → reason, one line>

## Skill Inventory & usage
| Skill | Scope | Used by | Notes |
Relevant skills deliberately not used: <skill → reason, one line>

## Coverage Matrix
## Results per role
### <Role>
- What was done / files / decisions / test results

## Integration status
## Verification against acceptance criteria
| Criterion | Evidence (command + result) | Pass? |

## Findings & fixes
## Limitations & remaining work
```
