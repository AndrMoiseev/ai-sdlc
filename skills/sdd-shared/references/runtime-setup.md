# Runtime and installation

Install the aisdlc-core skill bundle with its sibling folders, references and schemas. Read the sibling `sdd-shared/api.json` and require API version 2 for the shared document and role contracts. Resolve references, schemas and role instructions relative to that package.

From the project root, verify the required tool with `mise which sdd` or `mise which uv`. Use `mise exec --` for every invocation, including help and version checks. In sdd-setup, complete release verification before the first SDD CLI invocation. Then check CLI availability with `mise exec -- sdd --help`. For explorer assignments check `mise exec -- sdd explorer validate --help`; for apply also check `mise exec -- sdd apply --help-operation explorer_basis`. Report a missing executable or command before the dependent operation. Supply absolute project, request and output paths. Keep temporary inputs outside the project and skill collections.
