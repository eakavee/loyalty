# Oolio

[![CI](https://github.com/oolio-group/loyalty/actions/workflows/ci.yml/badge.svg)](https://github.com/oolio-group/loyalty/actions/workflows/ci.yml)

[Design System ↗](https://design.oolio.dev/)\
[Getting Started ↗](#getting-started)\
[Contribution Guidelines ↗](./CONTRIBUTING.md)

## Project structure

This turborepo uses bun as a package manager. It includes the following packages/apps:

```sh
├──.github
│  ├──actions …
│  └──workflows
├──apps
│  ├──payfac-adyen-service
│  ├──pos-kiosk-app …
│  ├──sso-whoami-service …
│  └──tags-backoffice-app …
├──common
│  ├──docker
│  ├──features
│  └──scripts
├──examples
│  ├──events-consumer-service
│  ├──go-http-service
│  └──oauth-cli-app
└──packages
   ├──sso-sdk
   ├──go-event-streaming
   └──payfac-proto
```

### apps

Home for web apps, api services and such. Package name for apps follow one of the following patterns

- `team-name-type(app|service|webhooks)`

### examples

Apps created as examples or templates for various packages or patterns.

### packages

Shared libraries, which are not executed as standalone apps

## Getting Started

```bash
# Clone the repo
git clone git@github.com:oolio-group/loyalty.git
```

### Requirements

> **Note**
> Linux/Mac OS are the preferred operating systems for development. If you're using windows use git bash terminal instead of windows cmd(You should also try Windows subsystem for linux - WSL for a better experience).

<details>
  <summary>Code Editor</summary>
  <!--Insert Vim ad here-->
  If you are new you can easily get started with [Visual Studio Code](https://code.visualstudio.com/)
</details>

<details>
  <summary>Nix</summary>
    > [Nix](https://nixos.org/) is a purely functional package manager that aims to make package management reliable and reproducible.  We use Nix to configure our development environment in combination with [direnv](https://github.com/direnv/direnv)

    Install Nix [https://nixos.org/download.html](https://nixos.org/download.html)

    _Arch Linux: https://wiki.archlinux.org/title/Nix#Installation_

</details>
<details>
  <summary>direnv</summary>
  [direnv](https://github.com/direnv/direnv) augments existing shells with a new feature that can load and unload environment variables depending on the current directory.

> Before each prompt, direnv checks for the existence of a .envrc file (and optionally a .env file) in the current and parent directories. If the file exists (and is authorized), it is loaded into a bash sub-shell and all exported variables are then captured by direnv and then made available to the current shell.

direnv looks for `.envrc` files in `pwd` and loads environment variables from `.env` files into your shell and configures Nix packages based on the `shell.nix` file.

#### Installation

See <https://github.com/direnv/direnv/blob/master/docs/installation.md>

#### Usage

```bash
// configure direnv for the current working directory.
cd loyalty
direnv allow .
```

</details>

> [!WARNING]
> Don't forget to follow direnv installtion guide to the end. [Install direnv](https://github.com/direnv/direnv/blob/master/docs/installation.md#from-system-packages)and [configure the shell hoook](https://github.com/direnv/direnv/blob/master/docs/hook.md).

### Running the Project

#### Install dependencies

Ensure all the dependencies are installed, using:

```bash
# Do a full install of package dependencies
bun install
```

Though this does not affect how we run the applications (with Tilt), it helps the local dev environment to work better with your IDE, make it ready to start the editing.

#### Run the apps and services

For Loyalty, run:

```bash
tilt up
```

For Feedback, run:

```bash
tilt up feedback
```

Afterward, the working stack will be available at http://loyalty.oolio.localhost for Loyalty, or http://feedback.oolio.localhost for Feedback

## How To

### Add changesets

> The changesets workflow is designed to help when people are making changes, all the way through to publishing. It lets contributors declare how their changes should be released, then we automate updating package versions, and changelogs, and publishing new versions of packages based on the provided information.

For detailed instructions see [CONTRIBUTING.md](./CONTRIBUTING.md#changesets)

## Packages

This repo contains several packages (npm) and is designed to give a modular experience in developing applications.

A package or an app can depend on other packages (like libraries).

\*\*For detailed instructions see [CONTRIBUTING.md](./CONTRIBUTING.md#package-naming)

### How to specify dependency

In `package.json` specify dev or prod dependency as follows.

```json
{
  "name": "@oolio/hello-world",
  "dependencies": {
    "@oolio-group/printf": "^1.0.2"
  }
}
```

## Open Source Software

When using free open source software, carefully check their license and requirements. Make note of it's dependencies and choose wisely. Use FOSSA to analyse dependencies and detect problematic licenses.

Make use of GitHub security vulnarability detection and Pull requests by the dependabot to stay up to date on security of our dependencies.
