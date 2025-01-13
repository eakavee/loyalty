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
  <summary>Awscli</summary>
  [Awscli](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) is a prerequisites for your shell and apps to properly connect and get data from our AWS account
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

### Building and Running the Project

#### Step 1: Setting up Awscli with the correct account

Before starting with the repo, make sure you have set up a Awscli profile that is correctly pointed to Oolio sso account ([736923576672](https://d-9767594201.awsapps.com/start/#/)), and is active in the current shell session.

If you haven't already, this is a good place to start:

```bash
aws configure sso
```

Once we have the account configured, it is best to make sure the sso session to AWS is active by running this after every while:

```bash
aws sso login
```

Note: _While working on multiple AWS accounts, this script [awsctx](https://github.com/shidil/awsctx) could be useful to switch between the context._

#### Step 2: Configure .env files

We use `.env` files to store environment variables per application directory. You can see `.env.example` files across all apps and services in this repo. Read the `.env.example` file to understand the variable requirements for an app or service.

<!-- Action item: check all .env.example files, It should be mandatory that all .env.example files work out of the box for dev env-->

Out of the box `.env.example` files should reflect the local development environment configuration, and it should just work for you.

> **Note** > `.env` files are not checked into our VCS for obvious security reasons. To get started, you'll need to copy your `.env.example` files to respective `.env` files.

```bash
# Copy .env.example to .env file
cp .env.example .env

# To do this for all apps automatically run configure script. This runs the above command for all apps recursively
bun run configure

# Allow direnv to load .envrc for the project
direnv allow .
```

<!-- # To update environment variable values or ask a peer dev to give you the .env file (pre filled) -->

#### Step 3: Configure build tools with Nix

We can now use the combination of Nix and direnv to automatically configure our development environment for Oolio. direnv loads the `.envrc` file in your oolio folder and tells Nix to instal packages defined in `shell.nix`.

```bash
# Allow direnv to load .envrc for the project
direnv allow .

# Wait for Nix installation

# Test node, bun and go
which node
which bun
which go
```

<!-- # To update environment variable values or ask a peer dev to give you the .env file (pre filled) -->

#### Step 4: Install monorepo dependencies

Now that the above steps are properly followed, we are good to verify by successfully running:

```bash
# Do a full install of package dependencies
bun install
```

#### Step 5: Build the monorepo

```bash
# Run a full build
bun run build

# Experience a full turbo build. This time turbo speeds up the build by using cache from previous build.
bun run build

# The next time you change something and run `bun run build` again, turbo cache will kick in and speed up the progress by building changed apps/packages only
```

### Load environment variables

If you have followed our [direnv ↗](#direnv) guild, you can load environment variables automatically with direnv whenever you enter the application directory.
Simple do `direnv allow .` when inside the application directory to tell direnv to load the .env files automatically from that directory.

### Play around more

```bash
# Run dev on all apps
bun turbo run dev

# Run unit tests
bun run test

# Clean build output
bun run clean

# Build shared packages only
bun run build:shared

# Rebuild without turbo cache
bun rebuild

# Purge node_modules and build output
bun run purge

# Build a single package and its dependencies
bun run build --no-deps --filter="@oolio/<package>"

# Build all loyalty apps
bun run build --filter="@oolio/loyalty-*"

# Run dev server on all loyalty apps
bun turbo run dev --filter="@oolio/loyalty-*"
```

## How To

### Quick start with docker-compose

See [quickstart readme](./common/local/README.md)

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

### Running Feedback Service

```bash
tilt up feedback
```
