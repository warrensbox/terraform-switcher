# How to update CHANGELOG with info on new release

> [!NOTE]
> 📝 This guide assumes the CHANGELOG is updated **before** the new version tag is created.

1. [Install GH CLI](https://github.com/cli/cli?tab=readme-ov-file#installation)
   - [Configure it](https://cli.github.com/manual/#configuration) (if haven't done it ever before)
1. [Install `gh-changelog`](https://github.com/chelnak/gh-changelog?tab=readme-ov-file#installation-and-usage) GH CLI extension
   - Ensure the `.changelog.yml` file is in the root of the repository:
     ```yaml
     ---
     file_name: CHANGELOG.md.new
     excluded_labels:
       - maintenance
       - dependencies
     sections:
       added:
         - feature
         - new feature
       changed:
         - backwards-incompatible
         - deprecated
       fixed:
         - bug
         - bugfix
         - enhancement
         - fix
         - fixed
     skip_entries_without_label: false
     show_unreleased: true
     check_for_updates: true
     logger: console
     ```
1. Pull latest data from the `origin`
1. Create new branch and name it accordingly (e.g. `docs/Update_CHANGELOG_with_<new_release_tag>`)
1. Run `gh changelog new --from-version <new_release_tag> --next-version <new_release_tag>` to generate CHANGELOG for new release
1. Open `CHANGELOG.md.new`, re-arrange log entries to improve readability where you see fit and copy everything below the `The format is based on […]` line (release version with the list of changes)
   - :warning: **NOTE**: The entry in `CHANGELOG.md.new` will also have the line with the `docs/Update_CHANGELOG_with_<…>` PR from the previous release listed. Please update this line by adjusting the version and the PR number (you can use [`gh-next-pr`](https://github.com/edgarrmondragon/gh-next-pr#gh-next-pr) GH CLI extension to print the number the next PR will get in the repository)
1. Open [`CHANGELOG.md`](CHANGELOG.md) and paste copied data right under the `The format is based on […]` line (keep empty line between this line and pasted data)
1. Push your changes using conventional commit messages like ``docs: Update CHANGELOG with `<new_release_tag>` ``, create PR and have someone from [CODEOWNERS](.github/CODEOWNERS) review and approve it
