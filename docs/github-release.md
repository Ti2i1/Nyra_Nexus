# First GitHub upload

**Repository name** `Nyra_Nexus`

**About text** Local-first AI development orchestration with persistent project memory, verified Git integration, and budgeted frontier-model assistance.

**Topics** `ai-agents`, `agent-orchestration`, `local-llm`, `llama-cpp`, `llm-research`, `software-engineering`, `human-in-the-loop`, `sandboxing`, `sqlite`, `git-worktree`, `wsl2`

## Upload the ZIP contents

1. Create a **private** GitHub repository named `Nyra_Nexus`. Leave it empty. GitHub offers to initialize a README, license and ignore rules, and the archive already supplies those files.
2. Extract `Nyra_Nexus.zip` into a fresh directory. Confirm that `README.md`, `LICENSE` and `.github/workflows/ci.yml` are at the root. The archive is a source snapshot. It does not contain Git internals.
3. From that directory, replace `YOUR-OWNER` with the account or organization that owns the repository:

~~~bash
git init -b main
git add -A
git diff --cached --stat
git commit -m "Initial Nyra_Nexus research preview"
git remote add origin https://github.com/YOUR-OWNER/Nyra_Nexus.git
git push -u origin main
~~~

Git records the identity and timestamp of that new commit. If an exact match to the supplied release commit is required, use the separate one-commit `Nyra_Nexus.bundle`:

~~~bash
git clone ./Nyra_Nexus.bundle Nyra_Nexus
cd Nyra_Nexus
git branch --show-current
git remote set-url origin https://github.com/YOUR-OWNER/Nyra_Nexus.git
git push -u origin main
~~~

4. Verify visibility and repository ownership in GitHub settings. Check the README and the first Actions run. Use the About panel for the description and topics. Set up a private reporting channel for the [security policy](../SECURITY.md).

The release author shown by Git is technical metadata. It makes no claim about legal ownership. The original development history remains with the local project. [GitHub first push instructions](https://docs.github.com/en/migrations/importing-source-code/using-the-command-line-to-import-source-code/adding-locally-hosted-code-to-github) · [Licensing decision](licensing.md)
