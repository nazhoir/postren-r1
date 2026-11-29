# Role Library

A catalog of role **archetypes** across domains. This is not a mandatory roster, and software is only one domain among many. Use it as raw material: pick from the section(s) matching the task (tasks often span several), then merge, split, or invent roles. Each entry lists *complementary partners* so the Coverage and Maker–checker rules are easy to check.

## Contents
1. Writing & content
2. Testing & QA (any kind of testing)
3. Research & analysis
4. Software development
5. Data & operations
6. Design & UX
7. Marketing & business
8. Legal, compliance & policy
9. Learning & training material
10. Planning & project management
11. Inventing a new role
12. Merging or splitting roles

---

## 1. Writing & content

| Role | Function | Complemented by |
|---|---|---|
| **Strategist / Outliner** (Produce) | Defines audience, goal, core message, structure, tone, style guide | Writer; Editor (checks fidelity to it) |
| **Researcher** (Produce) | Collects facts, quotes, statistics, and sources per section | Fact-Checker |
| **Writer / Drafter** (Produce) | Writes sections from the outline and style guide; parallelize per section or chapter | Editor |
| **Technical Writer** (Produce) | Documentation, tutorials, API/reference docs, release notes | Domain Expert Reviewer; Tester who follows the docs |
| **Copywriter** (Produce) | Short persuasive copy: headlines, emails, ads, landing pages | Brand/Tone Reviewer |
| **Editor** (Verify/Integrate) | Structure, flow, consistency across writers, clarity; owns the seams between sections | Writer |
| **Fact-Checker** (Verify) | Verifies each claim and number against primary sources | Researcher, Writer |
| **Proofreader** (Verify) | Grammar, spelling, punctuation, formatting, final polish | Editor |
| **Brand / Tone Reviewer** (Verify) | Voice, terminology, inclusivity, brand-guideline compliance | Writer, Copywriter |
| **Translator / Localizer** (Produce) | Adapts text to another language and culture | Native-speaker Reviewer (Verify) |
| **SEO / Distribution Specialist** (Produce) | Keywords, metadata, structure for discoverability | Editor |
| **Domain Expert Reviewer** (Verify) | Confirms technical, legal, or medical correctness | Writer |
| **Reader Test / Audience Proxy** (Verify) | Reads as the target audience and reports confusion, gaps, objections | Writer, Editor |

## 2. Testing & QA (any kind of testing)

Testing is a first-class domain: it applies to software, but also to documents, processes, data, prompts, forms, and physical-world workflows.

| Role | Function | Complemented by |
|---|---|---|
| **Test Strategist** (Produce) | Scope, risk analysis, test levels, environments, entry/exit criteria | Test Case Designer |
| **Test Case Designer** (Produce) | Cases from acceptance criteria, boundaries, equivalence classes, negative and edge scenarios | Test Executor; Coverage Reviewer |
| **Test Executor** (Verify) | Runs the cases and records actual vs expected with evidence | Test Case Designer; Bug Triage |
| **Automation Engineer** (Produce) | Turns stable cases into automated unit/integration/E2E scripts | Test Executor (validates the automation itself) |
| **Exploratory Tester** (Verify) | Unscripted sessions hunting unexpected behavior | Bug Triage |
| **Usability Tester** (Verify) | Task-based walkthroughs, friction points, comprehension | Design/UX roles |
| **Accessibility Tester** (Verify) | Keyboard, screen reader, contrast, standards (WCAG) | Frontend/Design roles |
| **Performance / Load Tester** (Verify) | Benchmarks, load, stress, bottleneck identification | Backend / Infra roles |
| **Security Tester** (Verify) | Defensive security checks within the agreed scope | Security reviewer; the owning developer |
| **Test Data Engineer** (Produce) | Builds realistic, safe test datasets and fixtures | Test Executor |
| **Regression Analyst** (Verify) | Confirms fixes and checks that old behavior still works | Bug Triage |
| **Bug Triage Analyst** (Integrate) | Deduplicates, ranks severity, writes reproducible reports | All testers; the owning fixer |
| **Coverage Reviewer** (Verify) | Checks that cases cover every acceptance criterion and risk | Test Case Designer |
| **Prompt / LLM Evaluator** (Verify) | Builds eval sets and rubrics for AI outputs, compares versions | Prompt author |
| **Document/Process Tester** (Verify) | Follows instructions or a process step by step to find ambiguities and gaps | Technical Writer, Process owner |

Typical testing team: Strategist + Case Designer + Executor + Triage (+ Exploratory/Usability/Performance as the risks demand).

## 3. Research & analysis

| Role | Function | Complemented by |
|---|---|---|
| **Researcher** (Produce) | Gathers information for one sub-topic/entity in a uniform format; parallelize per sub-topic | Fact-Checker; Synthesizer |
| **Source Verifier / Fact-Checker** (Verify) | Checks key claims against primary sources, flags weak or conflicting ones | Researcher |
| **Analyst** (Produce) | Computes, compares, finds patterns in the collected data | Skeptic/Reviewer |
| **Synthesizer** (Integrate) | Merges findings into conclusions and recommendations; resolves contradictions | Fact-Checker |
| **Skeptic / Devil's Advocate** (Verify) | Attacks conclusions: hidden assumptions, selection bias, alternative explanations | Synthesizer |

## 4. Software development

| Role | Function | Typical output | Complemented by |
|---|---|---|---|
| **System Analyst** (Produce) | Turns goals into requirements, acceptance criteria, edge cases, task breakdown | Requirement spec, user flow, acceptance criteria | QA uses its criteria as the basis for tests |
| **Architect** (Produce) | Module structure, design patterns, technology choices; prevents overengineering | Architecture design, technical plan | Code Reviewer; arbitrates technical conflicts |
| **Database** (Produce) | Schema, relations, indexes, constraints, migrations + rollback | ERD, migrations, indexing strategy | Backend; QA (data integrity) |
| **Backend** (Produce) | Business logic, endpoints, auth, validation, error handling | API contract, implementation, tests | Frontend; Security; QA |
| **Frontend** (Produce) | UI, components, state, client validation, loading/empty/error states, accessibility | Components, routing, API integration | Backend; QA |
| **Security** (Verify) | Auth/authorization, injection, XSS, CSRF, SSRF, IDOR, secrets, dependencies | Findings + risk classification + remediation | Backend/Frontend fix; form only if there is security or data-access impact |
| **DevOps & Infrastructure** (Produce) | Environments, Docker, CI/CD, deployment, monitoring, backup | Infra config, pipelines, deploy scripts | QA; Security |
| **Code Reviewer** (Verify) | Quality, maintainability, duplication, bugs, breaking changes, requirement fit | Severity-ranked review, approval status | Doesn't approve until critical/high findings are resolved |

QA for software uses the roles in section 2. Common patterns: small UI change → Frontend + Code Reviewer; full-stack feature → Analyst + Architect + Backend + Frontend (+ Database) + testers from section 2 + Code Reviewer; auth change → Backend + Security + testers; refactoring → Architect + module owner + testers + Code Reviewer.

## 5. Data & operations

| Role | Function | Complemented by |
|---|---|---|
| **Data Engineer** (Produce) | Ingestion, cleaning, transformation, pipelines | Data Validator |
| **Data Validator** (Verify) | Schema checks, missing values, duplicates, before/after reconciliation | Data Engineer |
| **Data Analyst / Visualizer** (Produce) | Metrics, charts, dashboards, insights | Skeptic; Data Validator |
| **Migration Planner** (Produce) | Migration order, rollback, cutover strategy | Risk Reviewer |
| **Process Designer** (Produce) | Maps and improves workflows, SOPs, runbooks | Process Tester |
| **Incident/Risk Reviewer** (Verify) | Stress-tests plans against failure scenarios | Migration Planner, DevOps |

## 6. Design & UX

| Role | Function | Complemented by |
|---|---|---|
| **UX Researcher** (Produce) | User needs, personas, journeys, interview/survey plans | Usability Tester |
| **UX/UI Designer** (Produce) | Flows, wireframes, visual design, design-system use | Accessibility Tester; Design Reviewer |
| **Content Designer** (Produce) | Microcopy, labels, error messages | Editor; Usability Tester |
| **Design Reviewer** (Verify) | Brand, consistency, accessibility, brief compliance | Designer |

## 7. Marketing & business

| Role | Function | Complemented by |
|---|---|---|
| **Market Researcher** (Produce) | Market size, competitors, audience insight | Fact-Checker; Skeptic |
| **Campaign Strategist** (Produce) | Positioning, channels, messaging, KPIs | Copywriter; Analyst |
| **Financial Modeler** (Produce) | Budgets, forecasts, unit economics, scenarios | Model Auditor |
| **Model Auditor** (Verify) | Checks formulas, assumptions, sensitivity | Financial Modeler |
| **Business Analyst** (Produce) | Requirements, process gaps, stakeholder needs | Reviewer |

## 8. Legal, compliance & policy

| Role | Function | Complemented by |
|---|---|---|
| **Policy/Contract Drafter** (Produce) | Drafts clauses, policies, terms | Compliance Reviewer |
| **Compliance Reviewer** (Verify) | Maps requirements to controls/clauses; flags gaps | Drafter |
| **Risk Assessor** (Produce/Verify) | Identifies and rates risks, proposes mitigations | Skeptic |

These roles support drafting and review; recommend qualified professional review before relying on the result.

## 9. Learning & training material

| Role | Function | Complemented by |
|---|---|---|
| **Curriculum Designer** (Produce) | Learning objectives, sequence, assessment plan | Pilot Learner |
| **Content Author** (Produce) | Lessons, exercises, examples | Subject-Matter Reviewer |
| **Assessment Writer** (Produce) | Quizzes, rubrics, answer keys | Assessment Reviewer (checks answers and difficulty) |
| **Pilot Learner / Reader Proxy** (Verify) | Works through the material as a novice and reports confusion | Content Author |

## 10. Planning & project management

| Role | Function | Complemented by |
|---|---|---|
| **Planner** (Produce) | Scope, milestones, dependencies, resourcing | Risk Reviewer |
| **Coordinator / Integrator** (Integrate) | Tracks status, resolves cross-team conflicts, owns the shared context | All roles |
| **Risk Reviewer** (Verify) | Challenges schedule and assumptions, finds single points of failure | Planner |

## 11. Inventing a new role

If no archetype fits, define the role with these five attributes. A role that can't fill all five is usually too vague:

1. **Function-based name**: "Payment Integration Agent", "Case Study Interviewer", not "Helper 2".
2. **One-sentence mandate**: what it is accountable for.
3. **Owned artifacts**: files/sections/decisions only it may change.
4. **Inputs and outputs**: what it needs from other roles, what it provides.
5. **Verification partner**: who checks its work.

## 12. Merging or splitting roles

- **Merge** when two roles always change together and have no meaningful interface between them (e.g. Researcher + Writer for a short blog post; Database + Backend for a small table). Effect: less coordination overhead.
- **Split** when one role holds more than one area of expertise that could run in parallel, or its context is too large for one subagent (e.g. one Writer per chapter, one Researcher per vendor). Effect: parallelism and focus.
- **Never merge** a maker with its checker.
