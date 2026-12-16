## Overview

`bop` is a command-line tool that gives any software project its own dedicated workspace for OpenCode. Instead of managing tools and configurations globally, `bop` runs OpenCode inside a container tied to the project folder you are working in.

## The Core Idea

Run `bop` inside a project folder. It uses Docker, following pre-defined templates, to create a container for that project and opens OpenCode inside it, ready to work on your files.

## Why It Exists

- **Project Isolation**: each project gets its own container, so your OpenCode environment stays tied to that project.
- **Zero Setup Friction**: no need to write configuration files for each project. Run `bop` and the environment comes from the templates.
- **Consistent Environments**: every project starts from the same reliable foundation.
- **Customizable**: the templates are plain files that you can edit to fit your needs.

## Templates

`bop` comes with initial templates for Docker (`compose.yml` and `Dockerfile`). They are created in `~/.config/bop` on first use. You can edit them manually, and `bop` always uses them from that location.

## How It Works

1. **Enter a project**: go to any project folder.
2. **Run `bop`**: the CLI uses Docker, following the templates.
3. **Work**: a container for that project is created and OpenCode opens inside it.

```mermaid
flowchart LR
    A["Project Folder"] --> B("bop")
    B -.->|"uses"| D("Docker")

    Templates["Templates"] -.->|"rules"| D
    B --> E["Project container"]
    E --> F(["OpenCode"])
```
