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
