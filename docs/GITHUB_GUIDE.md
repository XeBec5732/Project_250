# Pushing the Project to GitHub — Step by Step

## 1. One-time setup

1. Install Git: https://git-scm.com/downloads (on Windows, use "Git Bash" for the commands below).
2. Tell Git who you are (use the email of your GitHub account):
   ```bash
   git config --global user.name "Your Name"
   git config --global user.email "you@example.com"
   git config --global init.defaultBranch main
   ```
3. Create a GitHub account at https://github.com if you don't have one.

## 2. Create an empty repository on GitHub

1. Click **+** (top right) → **New repository**.
2. Name: `st-josephs-khulna-website` (any name works).
3. Choose **Public** (for a portfolio) or **Private**.
4. **Do not** tick "Add a README", ".gitignore" or "license" — the project already has them, and an empty repository avoids merge conflicts.
5. Click **Create repository** and keep the page open; it shows your repository URL, e.g. `https://github.com/<your-username>/st-josephs-khulna-website.git`.

## 3. Prepare the project folder

1. Unzip `school-website.zip` and open a terminal in the `school-website` folder (the one containing `README.md`).
2. Make sure your real secrets are **not** going to be uploaded. `.env` is listed in `.gitignore`, so it is skipped automatically — only `.env.example` (placeholder values) is committed.
3. (Recommended) Generate `go.sum` so the repository builds reproducibly:
   ```bash
   cd backend
   go mod tidy
   cd ..
   ```

## 4. Make the first commit

```bash
git init
git add .
git status            # check: .env and uploads/ must NOT appear in the list
git commit -m "Initial commit: St. Joseph's High School website (Go + PostgreSQL + Vanilla JS)"
```

## 5. Connect to GitHub and push

```bash
git branch -M main
git remote add origin https://github.com/<your-username>/st-josephs-khulna-website.git
git push -u origin main
```

**Login prompt:** GitHub no longer accepts your account password on the command line. Use one of:
- **Personal access token:** GitHub → Settings → Developer settings → Personal access tokens → *Fine-grained tokens* → Generate (give it *Contents: Read and write* on this repository). Paste the token when Git asks for a password.
- **GitHub CLI:** install https://cli.github.com, run `gh auth login`, then `git push` again.
- **GitHub Desktop:** File → Add local repository → select the folder → Publish repository.

Refresh the GitHub page — your files and README appear, and `docs/ER_diagram.md` shows the rendered diagram.

## 6. Everyday workflow after changes

```bash
git status                      # what changed
git add .                       # stage changes (or list specific files)
git commit -m "Add teacher photo upload preview"
git push
```

Write short commit messages that say *what* changed, e.g. `Fix notice pagination on mobile`.

## 7. Working with branches (good practice for a team project)

```bash
git checkout -b feature/results-page     # new branch
# …edit, add, commit…
git push -u origin feature/results-page
```
Then on GitHub click **Compare & pull request** → describe the change → **Merge**. Update your local copy:
```bash
git checkout main
git pull
```

## 8. Troubleshooting

| Problem | Fix |
|---|---|
| `remote origin already exists` | `git remote set-url origin <url>` |
| `rejected … fetch first` (you created a README on GitHub) | `git pull origin main --rebase` then `git push` |
| `Authentication failed` | Use a personal access token, not your password |
| Accidentally committed `.env` | `git rm --cached .env`, commit, push — **then change every password in it**, because it is in the history |
| Large file warning | Do not commit `uploads/` or database dumps; they are ignored by `.gitignore` |
