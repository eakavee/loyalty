<!-- omit in toc -->
# Contributing to Oolio

First off, thanks for taking the time to contribute! ❤️

<!-- omit in toc -->
## Table of Contents

- [Styleguides](#styleguides)
- [Commit Messages](#commit-messages)
- [Changesets](#changesets)
- [I Want To Contribute](#i-want-to-contribute)
- [Your First Code Contribution](#your-first-code-contribution)
- [Improving The Documentation](#improving-the-documentation)
- [Open Source Software](#open-source-software)

## Styleguides

### Commit Messages

We follow conventional commits guidelines for our commit messages and pull request titles.
Read more about conventional commits here https://www.conventionalcommits.org

```
<type>(<optional scope>): <description>

[optional body]

[optional footer(s)]
```

#### Examples

1. A bug fix made for oolio insights: `fix(insights): handle panics gracefuly`

   _this is a user facing change that requires a deployment_
2. New feature implemented for tags: `feat(tags): add ability to unassign tags`
   
   _this is a user facing change that requires a deployment_

3. Bump ESLint verson: `chore(deps): use latest eslint v9.1.1`
  
   _this is not a change that triggers a deployment to any apps_
   
### Changesets

A changeset is an intent to release a set of packages at particular semver bump types with a summary of the changes made.

> The changesets workflow is designed to help when people are making changes, all the way through to publishing. It lets contributors declare how their changes should be released, then we automate updating package versions, and changelogs, and publishing new versions of packages based on the provided information.

1. Add a changeset easily to a pull request
   ![ezgif-1-8ab9894d80](https://user-images.githubusercontent.com/4880359/196071482-f3abaaf4-4afb-4ce3-9ae3-20a4e774cb06.gif)

2. Using the changesets cli

   ```sh
    npx changeset

    # follow the guided cli wizard to create changesets for one or many packages
   ```

   https://github.com/changesets/changesets/blob/main/docs/adding-a-changeset.md


### Package naming


This repo contains several packages (npm) and is designed to give a modular experience in developing applications.
A package or an app can depend on other packages (like libraries).

Package name is organization scoped @oolio/<package-name> eg: `@oolio/greeter` or `@oolio-group/printf`

#### Scope/package name prefix

For shared packages use `@oolio-group` scope. eg: `@oolio-group/dash-sdk`
For apps use `@oolio` scope. eg: `@oolio/app-2`

To publish a package to GitHub repository, it must have `@oolio-group` scope.
Also Having two different scopes for apps and packages enables us to use `turbo run build --scope="@oolio-group/\*"` for building only shared packages.

#### Naming convention

```
  [vertical]-[name]-[type]
```

**examples:**

for sso vertical: `sso-login-app` `sso-whoami-service`

for insights vertical: `insights-dashboard-app` `insights-looker-service`

A react library: `react-localization`

In house SDK: `dynamodb-go-sdk`

### How to specify dependency

In `package.json` specify dev or prod dependency as follows.

```json
{
  "name": "@oolio/hello-world",
  "dependencies": {
    "@oolio-group/printf": "1.0.2"
  }
}
```
  

## I Want To Contribute

### Your First Code Contribution
<!-- TODO
include Setup of env, IDE and typical getting started instructions?
-->

### Improving The Documentation
<!-- TODO
Updating, improving and correcting the documentation

-->

### Open Source Software

When using free open source software, carefully check their license and requirements. Make note of it's dependencies and choose wisely. Use FOSSA to analyse dependencies and detect problematic licenses.
Make use of GitHub security vulnarability detection and Pull requests by the dependabot to staty up to date on security of our dependencies.
