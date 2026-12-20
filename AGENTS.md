# EmbedStock engineering rules

## Highest priorities
- Minimize user effort. Finding and recording physical items is the product, not warehouse bureaucracy.
- Prefer structural correctness: one authoritative source per fact, database constraints and atomic transactions over duplicated state and defensive branches.
- Every abstraction must justify its cost. No microservices, distributed synchronization, generic workflow engine or speculative framework.
- Read existing code and call chains before editing. Do not trust dependencies blindly. Optimize measured bottlenecks, preserve correctness.
- Never claim tests passed without executing them. Record blockers and actual evidence.
- Read docs/design.md and docs/progress.md before development. Update progress after verified changes. Do not redesign settled requirements without justification.
- Keep real inventory, databases, attachments, backups and credentials out of Git, especially because the repository is public.
- Do not expose the service publicly by default. Validate input, parameterize SQL, constrain attachment paths and protect mutations from cross-origin requests.
- Prefer cohesive changes and meaningful tests over excessive process. Do not require user intervention for routine implementation decisions.

## Git workflow
- Develop each cohesive feature on a dedicated feature branch; never commit unfinished implementation directly to main.
- Group related files into atomic commits. Avoid per-file, per-step and cosmetic progress commits; use a single feature commit where practical.
- Use one pull request per independently useful feature, not per minor implementation step. Open it when the feature is complete and ready for verification; document any blockers.
- Review against engineering rules, run relevant tests and CI, then squash merge only after acceptance. Do not merge unverified or incomplete work.
- Keep main history to one meaningful commit per completed feature. Do not rewrite published main history merely to tidy existing commits.
