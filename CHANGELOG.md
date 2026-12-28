# Changelog

All notable changes to hop are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and hop uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.11.1] - 2026-12-28

hop says when its zsh integration is missing, and `hop push` explains a refused
download again with the `curl` of macOS 27.3.

### Changed

- Homebrew says, at install and at each upgrade, which line to add to `~/.zshrc` for
  hop's zsh integration, and why: without it, zsh stops on "no matches found" at an
  unquoted pattern (`hop pull tools /var/log/*.log`) before hop runs.
- `hop doctor` warns that patterns need quotes when the zsh integration is missing. It
  only noted "zsh completion not set up".

### Fixed

- `hop doctor` said nothing of the zsh integration when there was no `~/.zshrc`, and
  took a commented-out line for the integration. It now reads `$SHELL` in the first
  case, and looks in `$ZDOTDIR` when it is set.
- `hop push` through a relay bucket, to an instance whose `curl` exits 0 after a failed
  download (macOS 27.3, when `--retry` is given), said that the file downloaded was not
  the one sent. It now reads the HTTP status, and says that S3 refused the download or
  that the instance cannot reach it. The file in place was never touched.

## [0.11.0] - 2026-12-18

`hop s3 pull` downloads several objects in one command, and hop is built with Go
1.27.5.

### Added

- `hop s3 pull` downloads several objects in one command: several keys, as the shell
  writes `acme-logs/2026/11/app.{17,18}.log`, mixed with patterns, into the current
  directory or the one given last. hop refused more than one key, and took the second
  for the local path. A key that is not there is reported and left out; the others
  come, and hop fails at the end.
- A key with braces that reached hop as it was (quoted: the shell expands braces only
  outside quotes) is no longer just "no such object": hop says why, and gives the
  pattern that takes the same objects when there is one (`app.1[78].log`).

### Security

- Built with Go 1.27.5, which fixes six vulnerabilities of the standard library in
  `net/http`, `mime` and `encoding/json` (CVE-2026-97044, CVE-2026-97047,
  CVE-2026-97048, CVE-2026-97049, CVE-2026-97050, CVE-2026-97053), the Docker image
  included.

## [0.10.1] - 2026-12-02

The Docker image is built from scratch, and every dependency is up to date.

### Changed

- The Docker image is built `FROM scratch`: hop, `session-manager-plugin`, the root
  certificates and the non-root user, nothing else. Alpine 3.24.3 carried 7 fixable
  HIGH vulnerabilities in BusyBox and OpenSSL that hop never used; the image now has
  no shell, no package manager, no OpenSSL and no BusyBox, and Trivy finds nothing in
  it. It is 34 MB. `docker run --entrypoint sh` no longer opens a shell in it.
- Dependencies updated: the AWS SDK for Go v2 (EC2, SSM, S3, STS, SSO, S3 transfer
  manager), `golang.org/x/sys`, `x/term` and `x/text`, `spf13/pflag`, and the Go build
  image.

## [0.10.0] - 2026-11-23

`hop pull` downloads several files in one command.

### Added

- `hop pull` downloads several files in one command: several paths, as the shell
  writes `/var/log/app.{17,18,19}.log`, or a pattern in the file name, which the
  instance expands: `hop pull tools '/var/log/app-2026-11-1*' logs/`. hop refused
  more than one path ("accepts between 2 and 3 arg(s)"), and looked for a file named
  with the `*` itself. The files land in the current directory, or in the directory
  given last; each has its own session, and one that fails does not stop the others.

## [0.9.2] - 2026-11-17

hop signs in before it asks to choose among instances it could not check.

### Fixed

- With an expired SSO sign-in, hop asked to choose between two instances of the same
  name where only one existed: the cache still held an instance under a name it no
  longer had, and hop could not query its account. Before a question about the
  instances found, hop now offers to sign in to their portal, queries the accounts
  behind it again, then searches once more: `hop pull app /var/log/app.log` goes to
  the one instance of that name. A no keeps the choice as the cache has it, and the
  question is not asked a second time. Without a terminal, the refusal says which
  accounts could not be checked.

## [0.9.1] - 2026-11-17

Installing with Homebrew no longer stops on a macOS warning.

### Fixed

- Installing or upgrading hop 0.9.0 with Homebrew showed a macOS warning ("Apple
  could not verify hop is free of malware"), and installed no completion. The cask had
  Homebrew run hop to write its completions, which Homebrew does before the step that
  clears the quarantine flag: macOS blocked the binary. The completions now come as
  files of the archive, which Homebrew links without running anything. hop itself was
  not affected, and the cask of 0.9.0 was corrected the same day.

### Changed

- The archives hold a `completions` folder, with the completion files for bash, zsh
  and fish.

## [0.9.0] - 2026-11-17

Tab completes the path on the instance for `hop pull` and `hop push`, and Homebrew
installs the completion with hop.

### Added

- Tab completes the path on the instance for `hop pull` and `hop push`, as scp does
  over SSH: `hop pull tools /var/log/<Tab>` lists that directory there, through a
  session that runs one command and writes nothing. It reads the directory as the
  session user, or with `sudo -n`, and only for an instance hop would act on without a
  question. A listing answers the next Tab for 30 seconds. When Tab has nothing to
  offer, zsh and bash say why under the command line. `remote_completion: false` in
  the configuration turns it off.
- The Homebrew cask installs the completion for zsh, bash and fish: `hop p<Tab>`
  offers `pull` and `push` without a line in `~/.zshrc`. `hop init` still adds what a
  completion file cannot: `noglob` in zsh, and an alias.

### Fixed

- `hop pull s3://bucket/key <Tab>` completes a local path, which is what follows a
  place in a bucket.

## [0.8.0] - 2026-11-17

The picker searches by words, on names, and its arrows go around the list.

### Changed

- The picker of `hop` and `hop s3` searches by words: every word typed must be in the
  line, whole, in any order, and separators do not matter. `2026 11 05`, `2026-11-05`
  and `20261105` all find `c2b_2026-11-05.csv.gz`. The lines that hold the words in
  the order typed come first. Letters scattered across a name (`shpapp`) no longer
  find it: in a list of names that look alike, they kept far too many lines.
- In a bucket, the picker compares what is typed to the names of objects and prefixes
  only. A number typed no longer finds objects by their size or by their date.
- The cursor goes to the first line found each time what is typed changes. In
  `hop s3` it stayed at the top of the list, away from the best match.
- ↑ at the top of the list leads to the bottom, and ↓ at the bottom to the top.
- The picker is hop's own, drawn with tcell: go-fuzzyfinder and three dependencies it
  brought are gone. It looks the same, and keeps the same keys.

## [0.7.0] - 2026-11-13

Finds a bucket among a hundred, and a file in a bucket: `hop s3` and `hop s3 ls` take
words and patterns to filter with.

### Added

- `hop s3 <words>` searches the buckets before opening the picker, as `hop` searches
  instances: one bucket found opens at once, several show in the picker, and only
  them. `hop s3 <bucket>/<prefix>` opens the picker at that place.
- `hop s3 ls <bucket>/<prefix> <words>` filters what the place holds: plain words,
  in any case, and patterns (`*`, `?`, `[abc]`). With `-R` it looks through every
  object below, which is how to find a file in a bucket. A pattern can also end the
  place: `hop s3 ls 'acme-logs/2026/*.log'`.
- `hop s3 ls` takes patterns for bucket names too: `hop s3 ls 'acme-p-*' logs`.
- `hop s3 pull` with a pattern in the key downloads every object of that prefix that
  fits, into a directory: `hop s3 pull 'acme-logs/2026/11/*.gz' logs/`.
- `hop s3 push` takes several files, or a pattern for them, to a destination that ends
  with `/`: `hop s3 push ./logs/*.gz acme-backups/logs/`.

### Changed

- `hop init zsh` now runs hop under `noglob`, so that zsh hands patterns to hop as
  typed instead of expanding them against the files of the current directory, or
  stopping on `no matches found`. hop reads patterns itself, those of local files
  included (`hop s3 push`, and `hop push` when a pattern names one file). Reload the
  integration (a new shell) to get it.
- `hop s3 ls <place> <more>` no longer answers "one place at a time": what follows the
  place is a filter.
- `hop s3 <word>` is a search, where it was an unknown command.

## [0.6.0] - 2026-11-12

`hop s3` on its own opens a picker over the S3 buckets, and walks the one you choose.

### Added

- `hop s3` on its own, in a terminal, opens a picker over the S3 buckets of every
  profile, as `hop` does over instances. Inside a bucket, the same picker shows its
  keys one level at a time: Enter on a prefix goes down, `..` goes back up, and Enter
  on an object downloads it to the current directory, after a question. Without a
  terminal, `hop s3` still prints its help.

## [0.5.0] - 2026-11-12

Adds `hop s3`, for the S3 buckets of every account, and lets `hop push` carry files
of any size through a relay bucket.

### Added

- `hop s3 ls` lists the S3 buckets of every AWS profile, each with the region it lives
  in, from one `ListBuckets` call per profile, cached like the instances. Words filter
  the list, and `-p`, `-r` and `-e` narrow it. Listing instances never calls S3.
- `hop s3 ls <bucket>/<prefix>` lists the objects of a bucket, grouped at the next `/`,
  with the options of `ls`: `-l`, `-h`, `-a`, `-R`, `-t`, `-S` (they combine, as in
  `-alh`), plus `--reverse` and `--json`. The bucket is found like an instance, among
  the buckets listed: by its exact name or whole words of it, after a question
  otherwise. After `s3://` the name is exact, which also reaches a bucket of another
  account with `-p`; hop asks before it uploads to one.
- `hop s3 pull <bucket>/<key> [local-path]` downloads an object, a large one as ranges
  fetched in parallel, and compares its size and the checksum S3 holds for it.
- `hop s3 push <local-file> <bucket>[/<key>]` uploads a file, as a multipart upload
  from 16 MB on, aborted when it fails or is interrupted. It never replaces an object
  without asking (`--force` for scripts), and compares the CRC32 on both sides.
- `hop ls`, `hop pull` and `hop push` take an `s3://` place and then do the same:
  `hop ls -lh s3://acme-logs/`, `hop pull s3://acme-logs/app.log`,
  `hop push dump.sql s3://acme-backups/`.
- `hop push` sends a file of more than 64 KB through a relay bucket, named under
  `relay_buckets` in hop's configuration: hop uploads it under a random key, the
  instance fetches it with a signed URL (it needs `curl` or `wget` and a way to reach
  S3, but no S3 permission), the SHA-256 is compared before the destination is touched
  and after, and the object is deleted. hop never creates the bucket, and without one
  the 64 KB limit stays. `--relay` sends a small file the same way, which keeps its
  content out of the SSM command history.
- The IAM policy in the README has three more statements: `S3Buckets` and `S3Objects`,
  to drop without `hop s3`, and `RelayBucket`, to drop without a relay bucket.

### Changed

- `s3` is now a command: to search an instance by that word first, write
  `hop -- s3 gateway` or put the word elsewhere (`hop gateway s3`).
- `hop ls -h` and `hop s3 ls -h` still show the help; next to `-l`, `-h` means sizes in
  KB, MB and GB.
- The message of `hop push` for a file over 64 KB names `relay_buckets` instead of
  sending you to S3 by hand.
- hop is built with Go 1.27.4. Go 1.27.3 carried GO-2026-6859, a crash of HTTP/1
  servers in `net/http`: hop serves nothing over HTTP, and is not affected.

### Fixed

- Profiles behind one SSO portal no longer renew its token all at once. When the
  access token had expired, each profile queried in parallel renewed it and rewrote
  the same cache file: one of them lost the race and was reported as
  `SSO token expired`, with `hop login` as the fix, though the token was good and the
  next run worked. The first profile of a portal now resolves its credentials alone,
  and the others follow with the renewed token. `hop ls`, `hop scan`, the search and
  `hop s3` are covered. Should another program still win the race for the file, hop
  no longer calls it an expired token.

## [0.4.0] - 2026-11-07

Adds `hop pull`, which downloads a file through Session Manager.

### Added

- `hop pull <instance> <remote-path> [local-path]` downloads a file through a Session
  Manager session that runs a single command (`AWS-StartNonInteractiveCommand`): no
  SSH key and no size limit. The file is read as the session user, or with `sudo -n`,
  and renamed into place once the SHA-256 matches on both sides. The IAM policy in the
  README adds that document to `ssm:StartSession`.

## [0.3.2] - 2026-11-04

Fixes to `hop push` and to what the help says about CloudTrail.

### Fixed

- The README and the help of `hop run` and `hop push` said that CloudTrail keeps the
  command and the pushed file. CloudTrail records the call but hides its parameters:
  the command and the file content stay in the SSM command history of the account.
- `hop push` announced files of up to 400 KB, but SSM Run Command refuses a command
  over 97 KB with its document, and the file goes in base64: past about 72 KB,
  SendCommand failed and nothing was written on the instance. The limit is now
  64 KB, checked before anything is sent, and a command that is too large for SSM
  gets a clear error.

## [0.3.1] - 2026-10-31

Fixes from an audit of the experimental GCP support.

### Fixed

- GCP (experimental): instances sort after the AWS ones, grouped by project, instead of
  among the first AWS profile's. Tab completion no longer starts gcloud in the
  background, which would open a console window on Windows. A project answering 403
  for a quota, or a zone that does not answer, is reported instead of looking empty.
  `-p gcp:<project>` that matches nothing, and `-p gcp` with `-r`, now say so. The
  gcloud token is no longer waited for past the timeout on Windows, and a project
  listed twice is queried once. `-p` completion offers `gcp`.
- The documentation covers GCP in the Docker notes, the security notes, exit codes,
  limits and environment variables, and `hop --help`.

## [0.3.0] - 2026-10-31

This release adds experimental GCP support: hop finds Compute Engine instances across
your GCP projects and opens shells on them through IAP.

### Added

- GCP support, experimental: with `gcp_projects` in the configuration (`["*"]` for every
  project gcloud's account can see), `hop ls` and the search list the Compute Engine
  instances of those projects as `gcp:<project>`, in their zone, and `hop <name>`
  opens a shell through IAP with `gcloud compute ssh --tunnel-through-iap`, after
  checking that the instance is still the one listed. GCP does not record shell
  sessions: hop says so, and `transcript: require` refuses them. `run`, `tunnel`,
  `push` and `ssh-proxy` are AWS only for now: on a GCP instance they print the
  gcloud command that does it. `hop doctor` checks gcloud.
- An animated demo in the README and on the site, recorded with VHS against a
  fictional fleet (`docs/demo`). It replaces the site's typed mockup, which showed a
  line hop never prints.

## [0.2.0] - 2026-10-31

This release brings ssh, scp and rsync by instance name, and the shell integration to
bash and fish.

### Added

- `hop ssh-proxy`, a `ProxyCommand` for ssh, and `hop init ssh`, which prints the
  `~/.ssh/config` block for it. After `hop init ssh >> ~/.ssh/config`,
  `ssh ec2-user@tools.hop` reaches the instance hop finds for `tools`, through
  Session Manager (`AWS-StartSSHSession`), and so do `scp`, `rsync`, `git`, `sftp` and
  editors' remote mode. ssh gives hop no terminal, so only an unambiguous match
  connects. With `transcript: require`, hop refuses: Session Manager does not log
  SSH. The block runs hop by its full path, since editors start ssh with a short
  `PATH`.
- `hop init bash` and `hop init fish`, like `hop init zsh`: completion, and an
  optional `--alias` with the same completion. The bash version works with or without
  the `bash-completion` package.
- README: a comparison with other Session Manager clients, with what each does
  better.

### Changed

- When `session-manager-plugin` is not on `PATH`, hop also looks where its installers
  put it (`/opt/homebrew/bin`, `/usr/local/bin`, `/usr/local/sessionmanagerplugin/bin`,
  `/usr/bin`, or `Program Files\Amazon\SessionManagerPlugin\bin` on Windows).
  `hop doctor` looks there too.
- `--alias` refuses names that start with `-`, which a shell would read as an option.
- IAM policy in the README: `ssm:StartSession` on the `AWS-StartSSHSession` document,
  for ssh.

## [0.1.7] - 2026-10-30

This release publishes the renamed Homebrew cask through the release pipeline and
fixes concurrent cache writes on Windows.

### Fixed

- Windows: two hop processes saving the cache at the same time could overwrite each
  other. A lock file being deleted answers "access is denied" on Windows, which was
  taken as no lock; it now counts as held, and the atomic rename of the cache and of
  `recents.json` is retried while another process has the file open.

### Changed

- The Homebrew cask is now `hop-cli` (`brew install --cask morganseznec/tap/hop-cli`).
  It still installs the `hop` command. Homebrew's main repository has an unrelated
  `hop` cask, which `brew upgrade --cask hop` picked instead of this one. Installs of
  `morganseznec/tap/hop` are migrated on the next `brew upgrade`.

## [0.1.6] - 2026-10-30

The changes below shipped in 0.1.6. The 0.1.5 tag points to the same commit, but its
GitHub release never started: the list of allowed GitHub Actions did not include the
one the SLSA provenance generator uses to upload its file. Only the 0.1.5 container
image was published.

### Added

- README: a quick start, the instance requirements, a ready-to-paste IAM policy and
  the instance role's needs for session logging, a comparison with other tools, SSH
  and `scp` through `hop tunnel`, and a sample of what hop prints.
- [docs/reference.md](docs/reference.md): exit codes, every field of `hop ls --json`,
  limits, environment variables, the `AGENT` and `LOGGING` values, file locations.
- This changelog.
- `hop ls --json` gives each row `fetched_at`, `stale` and `error`, and reports the
  unreachable accounts on stderr, as `hop ls` does (#6).
- `-e` accepts the words that already counted as prod or test (`dev`, `staging`,
  `qa`, `uat`, `recette`...) and refuses any other (#6).
- Help: every command starts with its summary, and `run`, `push`, `login`, `scan` and
  `doctor` have examples. Errors point to the next step: the IAM permissions for a
  denied call, the region to enable or drop, the network for a timeout, `hop login
  --status` for an unknown portal, `hop completion` for a shell other than zsh.

### Changed

- `hop run --timeout` above one hour also raises the command's execution timeout,
  which `AWS-RunShellScript` otherwise caps at one hour (#6).
- `transcript: require` reads the session logging settings again right before a
  shell, instead of trusting the cache (#6).
- `hop push` checks the remote path and the file size before looking up the instance
  or signing in (#6).
- Messages name hop's real configuration file (XDG, Windows) and the AWS config file
  in use, instead of `~/.config/hop/config.yaml` and `~/.aws/config`.
- Profiles with `mfa_serial` are skipped with an explanation instead of failing at
  every refresh, and `hop doctor` reports them (#6).
- Release pipeline: the image is scanned by digest for both platforms before it is
  signed and tagged, the publish job uses no GitHub Actions cache, the BuildKit and
  binfmt images are pinned by digest, the vendored code of `session-manager-plugin`
  is scanned, the job that publishes the Homebrew cask runs in a `release`
  environment restricted to version tags, and Dependabot waits 7 days before
  proposing a new version (security updates are not delayed) (#5).

### Fixed

- Ctrl-C at a yes/no question takes effect at once and exits with 130. Before, the
  Enter that followed gave the default answer, which could start a sign-in (#6).
- `hop run` keeps polling through throttling, network errors and AWS 5xx errors until
  its timeout, and every error carries the command ID (#6).
- Builds made with `go install` report their module version instead of `dev` (#6).
- A first run without credentials, or a scope emptied by `-p`, `-e`, `-r` or
  `include`/`exclude`, says why and what to do (#6).
- Smaller fixes: long match lists are capped, the cache drops the profiles removed
  from the AWS files, `-r` is validated, no relative paths are used without a home
  directory, `recents.json` is written atomically, `TerminateSession` has its own
  timeout, and completion offers the newer regions (#6).

## [0.1.4] - 2026-10-30

The GitHub release of v0.1.4 is incomplete: a GitHub Actions incident interrupted the
release workflow, so it carries only the provenance file, without archives, Linux
packages or checksums, and the Homebrew cask stayed at 0.1.3. The Docker image
`ghcr.io/morganseznec/hop:0.1.4` is complete.

### Changed

- A word search no longer queries every account again: on a miss, hop queries only
  the profiles and regions whose data is more than a minute old (#4).
- Before acting on an instance whose data is more than a minute old, hop looks it up
  again. A gone, stopped, renamed or re-addressed instance is not acted on: hop says
  what changed and searches once more. If the lookup fails, a shell or a tunnel goes
  ahead, while `run` and `push` ask first and refuse without a terminal (#4).
- `run` and `push` ask before acting on a private IP when several profiles are in
  scope. Hybrid nodes (`mi-`) report their own name and IP, so only their ID connects
  without a question (#4).
- Faster inventory: agent states read 50 at a time, the EC2, SSM agent and session
  logging calls made in parallel, 16 profile/region pairs at a time, and the
  credentials of a profile resolved once for all its regions (#4).
- `hop login` also refreshes the assumed roles whose `source_profile` leads to the
  portal (#4).
- The cache merges what other hop processes saved meanwhile, and keeps the most
  recent data of each profile and region (#4).

### Fixed

- When one inventory call fails, the last known session logging settings and agent
  states are kept (#4).
- An instance seen through two profiles is listed under the profile whose data is
  healthy and recent (#4).

### Added

- Ko-fi link in the README and on the repository page (#3).

## [0.1.3] - 2026-10-30

### Security

- Error messages are scrubbed of access keys, secret keys and session tokens before
  they are printed or cached. A `credential_process` whose output the SDK could not
  parse had it quoted in full (#2).
- `hop push` decodes the file in a private `mktemp -d` folder, instead of a
  predictable name in `/tmp` that another local user could create first (#2).
- `hop scan` removes terminal escape sequences from `Name` tags before printing
  them (#2).
- The release workflow builds only tagged commits that are on `main`, and runs the
  tests in a separate job with a read-only token (#2).

### Fixed

- A comment after a section header (`[profile prod] # production`) no longer hides
  the profile and moves its keys to the previous one (#2).
- `hop scan` lists the regions it could not read, instead of reporting them as
  empty (#2).

### Changed

- README: the hop logo (#1); the verification commands pin the exact workflow and
  tag, and the Docker example mounts `~/.aws` read-only (#2); the Go Report Card
  badge is gone.

## [0.1.2] - 2026-10-30

### Added

- Each release carries a Sigstore signature of `checksums.txt`
  (`checksums.txt.sigstore.json`) and a SLSA provenance (`hop.intoto.jsonl`).
- Fuzz tests for the INI parser, the search, shell quoting and tag cleaning, run by
  CI.
- SECURITY.md links the private report form and states response times.

## [0.1.1] - 2026-10-30

### Fixed

- The Homebrew cask is published: v0.1.0 was released without it.
- Release assets are attested even when a later step of the release fails.

## [0.1.0] - 2026-10-30

First release.

### Added

- Inventory of the EC2 instances of every AWS profile on the machine, each profile in
  its own region, queried in parallel and cached. SSO logins grouped by portal.
- Search by name, words, instance ID or private IP that never guesses: IDs and IPs
  match exactly, partial matches ask first, and nothing acts without a terminal.
- Session logging check before every shell.
- `hop run`, `hop tunnel` and `hop push`; `hop doctor` and `hop scan`; zsh
  integration (`hop init zsh`).
- Binaries for macOS, Linux and Windows on amd64 and arm64, `.deb`, `.rpm`, `.apk`
  and Arch Linux packages, and a hardened Alpine image on GHCR. The Homebrew cask
  came with v0.1.1.

[Unreleased]: https://github.com/morganseznec/hop/compare/v0.11.1...HEAD
[0.11.1]: https://github.com/morganseznec/hop/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/morganseznec/hop/compare/v0.10.1...v0.11.0
[0.10.1]: https://github.com/morganseznec/hop/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/morganseznec/hop/compare/v0.9.2...v0.10.0
[0.9.2]: https://github.com/morganseznec/hop/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/morganseznec/hop/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/morganseznec/hop/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/morganseznec/hop/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/morganseznec/hop/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/morganseznec/hop/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/morganseznec/hop/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/morganseznec/hop/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/morganseznec/hop/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/morganseznec/hop/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/morganseznec/hop/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/morganseznec/hop/compare/v0.1.7...v0.2.0
[0.1.7]: https://github.com/morganseznec/hop/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/morganseznec/hop/compare/v0.1.4...v0.1.6
[0.1.4]: https://github.com/morganseznec/hop/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/morganseznec/hop/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/morganseznec/hop/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/morganseznec/hop/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/morganseznec/hop/releases/tag/v0.1.0
