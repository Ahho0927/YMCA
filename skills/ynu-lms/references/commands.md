# YMCA commands and output

`COURSE` accepts an internal `KOG...` ID or a seven-character lecture code. An uncached course code can trigger a scan of current courses. If multiple courses match, use any year, term or other course information in the request to resolve the match, or ask the user to choose. Replace the ID placeholders below with values returned by YMCA.

| Request | Command | How to use the result |
|---|---|---|
| Current courses | `ymca courses list --json` | Use `id`, `name` and `term` to identify courses. `code` may be absent. |
| Course or lesson information | `ymca courses COURSE show --json` | Read `course` and `lessons`. Use `lessons[].name` verbatim for lesson selection. |
| Reports in one course | `ymca courses COURSE reports list --json` | Read `deadline` and `submission_status`. The list fetches report details for these fields and omits the instructions. |
| Reports across current courses | `ymca courses '*' reports list --json` | Match `course_id` to course names when needed. Apply the requested date or submission-state filter. Sort dates across courses. |
| Instructions for one report | `ymca courses COURSE reports REPORT_ID show --json` | Use `content`, the report date fields and submission status. |
| Course materials | `ymca courses COURSE materials list --json` | Use each material group's `id`. Add `--lesson '第１回'` with the actual displayed lesson name to filter. |
| Details for one material group | `ymca courses COURSE materials MATERIAL_ID show --json` | Use `files[].id` to select an attachment. `links`, when present, lists links separately. |
| One attachment | `ymca courses COURSE materials MATERIAL_ID download FILE_ID --output ./downloads --json` | Report the actual save `path` or the row's `error`. |
| All attachments in one group | `ymca courses COURSE materials MATERIAL_ID download '*' --output ./downloads --json` | Omitting the file selector also selects all attachments in the group. |
| All attachments in a lesson | `ymca courses COURSE materials '*' download --lesson '第１回' --output ./downloads --json` | Use the exact lesson name, including full-width digits when present. Missing or duplicate lesson names cause an error. |
| All attachments in one course | `ymca courses COURSE materials '*' download --output ./downloads --json` | Omit `--lesson` only when the request covers the whole course. |
| Notices | `ymca notices list --json` | Use the global notice list. Check `unread` when present and select the notice IDs needed for details. |
| One notice | `ymca notices NOTICE_ID show --json` | Read `content` and attachment metadata. This command does not download notice attachments. |
| LMS system announcements | `ymca topics list --json` | Read the dates, titles and IDs of Topics on the LMS home page. |
| Syllabus | `ymca courses COURSE syllabus --json` | Add `--year YYYY` for a specific academic year or `--url-only` for the URL without fetching the syllabus body. |
| Profile or session | `ymca profile show --json` or `ymca auth status --json` | `auth status` checks the saved session against the LMS. |

`courses '*'` covers the distinct courses in the academic year and terms currently selected in the LMS. Wildcard detail commands can fetch every matching item's body. `reports` covers the CoursePower report assignment type. For a broader request that includes tests or other activities, inspect the relevant course details and describe what information is available for each item type.

`deadline: null` means there is no known submission deadline in the result. `available_until` is the visibility limit. `submission_status` is the LMS label and may be in Japanese. Use the date and status independently. Repeat downloads selectively because rerunning one that succeeded can create a numbered copy. Downloads that span a course or lesson can use course and lesson subdirectories.

## JSON and exit codes

Success uses each command's native JSON shape. Single-item details are objects. Lists and successful wildcard queries return arrays, with `[]` for an empty selection. `auth login` is interactive and its successful output is text. Help and version checks work offline and use text.

With `--json`, a failed command emits one object with a top-level `error` string. If it produced data, the object includes `results`. For example, a wildcard request can return `{"error":"…","results":[…]}` with a nonzero exit code. An error without `results` provides no result data.

| Exit | Interpretation |
|---|---|
| `0` | The command finished. In a download array, inspect the rows for both saved paths and skipped items. |
| `1` | Request, parsing, setup or service failure. Report the affected scope and any usable `results`. |
| `2` | Invalid invocation. Check the relevant `--help` and correct the arguments. |
| `3` | Missing or expired session. Preserve any partial results and stop until the user logs in again. |

A download row with `path` represents a saved attachment. A row with `error` records a skip or failure and may include the material `id`, `file_id`, or `course_id` for multi-course downloads. The same row format applies inside `results` after a fatal error. An item-level error can also appear as `Warning:` on stderr. Report saved counts and skipped or failed items separately. If execution fails before valid JSON is emitted, use the execution error and stderr to explain what could not be verified.
