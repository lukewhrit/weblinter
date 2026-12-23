# Security policy

## Supported versions

weblinter is pre-1.0. Security fixes are made on the `main` branch and included in the next release.

## Reporting a vulnerability

Please **do not** open a public issue for security problems.

Report vulnerabilities privately through GitHub's [private vulnerability reporting](https://github.com/lukewhrit/weblinter/security/advisories/new). Include a description of the issue, steps to reproduce it, and the impact you expect.

You can expect an acknowledgement within a week. Once the issue is confirmed, a fix will be prepared and released, and you will be credited in the advisory unless you prefer otherwise.

## Scope

weblinter reads files from a build directory that you choose and does not make network requests. Issues of particular interest include reading files outside the build directory, crashes or excessive resource use on crafted input files, and problems in release artifacts.
