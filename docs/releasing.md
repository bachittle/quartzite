# Making a release

Versions are git tags such as `v0.1.0`. Pushing one makes the release:
`.github/workflows/release.yml` runs the tests, builds the downloads, installs
one to check it, and publishes the page.

1. Write the version's entry at the top of `CHANGELOG.md`, in plain words. It
   becomes the release page.
2. Try it on your own computer:

   ```
   scripts/build-release.sh v0.1.0
   scripts/test-release.sh v0.1.0
   scripts/release-notes.sh v0.1.0
   ```

   The Windows download is built and tried on GitHub, for every pull request:
   `scripts/build-windows.ps1` and `scripts/test-windows.ps1`. The run keeps the
   zip and pictures of the app as an artifact.

3. Merge that to `main` through a pull request, and wait for CI to pass.
4. Tag `main` and push the tag:

   ```
   git tag v0.1.0
   git push origin v0.1.0
   ```

5. When the workflow is done, run the install command from the README on a
   computer that is not this one.

To see the page before it is public, make a draft release for the tag on GitHub
first. The workflow fills it in and publishes it.

If a release is broken, fix it with a new version. Don't move a tag: people may
already have the old download under that name.

## The downloads

| file | for |
|---|---|
| `quartzite_darwin_arm64.tar.gz` | Mac with Apple silicon |
| `quartzite_darwin_amd64.tar.gz` | Mac with Intel |
| `quartzite_linux_amd64.tar.gz` | Linux on Intel or AMD |
| `quartzite_linux_arm64.tar.gz` | Linux on ARM |
| `quartzite_windows_amd64.zip` | Windows: the app and the program |
| `checksums.txt` | SHA-256 of each archive; the install scripts check it |
| `install.sh`, `install.ps1` | the scripts behind the one-line installs |

They are not signed by Apple or Microsoft. The install commands are not affected,
because macOS and Windows only stop programs that a browser downloaded. The
README has the way around it.
