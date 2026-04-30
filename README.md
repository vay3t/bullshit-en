# bullshit — New-Age Bullshit Generator (English)

CLI port of the [New-Age Bullshit Generator](https://sebpearce.com/bullshit/) web app. Generates random, new-age nonsense in English.

## Requirements

- Go 1.21+

## Build

```bash
go build -o bullshit .
```

## Usage

```
./bullshit [flags]
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-n int` | `5` | Number of sentences to generate |
| `-t int` | random | Topic index (0–4); see topics below |
| `-full` | false | Generate a full page (heading, sub-heading, paragraphs, quote) |
| `-verbose` | false | Show section labels — only effective with `-full` |

### Topics

| Index | Theme |
|-------|-------|
| 0 | Explaining |
| 1 | Warnings |
| 2 | Future hope |
| 3 | You & your problems |
| 4 | History |

## Examples

```bash
# 5 random sentences
./bullshit

# 3 sentences from the "warnings" topic
./bullshit -n 3 -t 1

# Full page, plain text
./bullshit -full

# Full page with section labels
./bullshit -full -verbose
```

### Sample output (`-full -verbose`)

```
=== HEADING ===
You must take a stand against materialism.

=== SUB-HEADING ===
Yes, it is possible to extinguish the things that can destroy us, but not without
health on our side. Without learning, one cannot dream.

=== THIRD HEADING ===
It can be difficult to know where to begin.

=== PARAGRAPH 1 ===
The goal of supercharged waveforms is to plant the seeds of aspiration rather than
bondage. We dream, we vibrate, we are reborn. Consciousness is the nature of
awareness, and of us.

=== PARAGRAPH 2 ===
We are in the midst of an unified flowering of inspiration that will become our
stepping-stone to the cosmos itself. Who are we? Where on the great vision quest
will we be aligned? Reality has always been aglow with lifeforms whose essences
are enveloped in ecstasy.

=== PARAGRAPH 3 ===
Have you found your path? The universe is calling to you via supercharged
electrons. Can you hear it? If you have never experienced this fusion of
unfathomable proportions, it can be difficult to self-actualize.

=== QUOTE ===
By blossoming, we heal.
```
