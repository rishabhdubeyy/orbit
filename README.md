# Orbit

**Orbit** is a simple CLI tool to track GitHub user activity. It fetches recent events of a GitHub user and summarizes their pushes and pull requests in the terminal.

---

## Features

- Fetches the latest GitHub events for a user
- Counts the number of `PushEvent`s (commits pushed)
- Counts the number of `PullRequestEvent`s (PRs opened)
- CLI-friendly output

---

## Installation
https://github.com/rishabhdubeyy/orbit
1. Make sure you have [Go](https://golang.org/dl/) installed (Go 1.20+ recommended).  
2. Clone the repository:

```bash
git clone https://github.com/rishabhdubeyy/orbit.git
cd orbit
````

3. Build the executable:

```bash
go build -o orbit
```

---

## Usage

```bash
./orbit <github-username>
```

Example:

```bash
./orbit rishabhdubeyy
```

Sample output:

```
==========rishabhdubeyy==========
- Pushed total 5 commits
- Total 2 PR by rishabhdubeyy
```

---

## Notes

* Orbit uses the GitHub public API, so rate limits may apply (60 requests per hour for unauthenticated requests).
* The tool currently tracks `PushEvent` and `PullRequestEvent` only.

---