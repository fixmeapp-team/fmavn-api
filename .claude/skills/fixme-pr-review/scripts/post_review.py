#!/usr/bin/env python3
"""Preview or post a GitHub PR review: one thread per issue plus a main comment."""

import argparse
import json
import re
import subprocess
import sys

SEVERITY_ORDER = {"Critical": 0, "Major": 1, "Minor": 2}
HUNK_PATTERN = re.compile(r"^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@")


def run_gh(*gh_arguments, input_text=None):
    gh_result = subprocess.run(
        ["gh", *gh_arguments], input=input_text, capture_output=True, text=True
    )
    if gh_result.returncode != 0:
        sys.exit(f"gh failed: {gh_result.stderr.strip()}\n{gh_result.stdout.strip()}")
    return gh_result.stdout


def parse_patch_lines(patch_text):
    """Return the (side, line) pairs GitHub accepts a comment on."""
    line_keys = set()
    old_line = new_line = 0
    for patch_line in patch_text.split("\n"):
        hunk_match = HUNK_PATTERN.match(patch_line)
        if hunk_match:
            old_line, new_line = int(hunk_match[1]), int(hunk_match[2])
        elif patch_line.startswith("+"):
            line_keys.add(("RIGHT", new_line))
            new_line += 1
        elif patch_line.startswith("-"):
            line_keys.add(("LEFT", old_line))
            old_line += 1
        elif patch_line.startswith(" "):
            line_keys.add(("RIGHT", new_line))
            line_keys.add(("LEFT", old_line))
            old_line += 1
            new_line += 1
    return line_keys


def check_finding(finding_item, finding_label):
    if not isinstance(finding_item, dict):
        sys.exit(f"{finding_label}: must be an object")
    for field_name in ("path", "description"):
        field_value = finding_item.get(field_name)
        if not isinstance(field_value, str) or not field_value.strip():
            sys.exit(f"{finding_label}: '{field_name}' is required")
        if "\n" in field_value:
            sys.exit(f"{finding_label}: '{field_name}' must be one line")
    if type(finding_item.get("line")) is not int or finding_item["line"] < 1:
        sys.exit(f"{finding_label}: 'line' must be a positive number")
    if finding_item.get("severity") not in SEVERITY_ORDER:
        sys.exit(f"{finding_label}: 'severity' must be one of {', '.join(SEVERITY_ORDER)}")
    if finding_item.setdefault("side", "RIGHT") not in ("LEFT", "RIGHT"):
        sys.exit(f"{finding_label}: 'side' must be LEFT or RIGHT")


def load_findings(file_path):
    with open(file_path, encoding="utf-8") as findings_file:
        finding_items = json.load(findings_file)
    if not isinstance(finding_items, list):
        sys.exit("The findings file must hold a JSON list")
    for finding_index, finding_item in enumerate(finding_items):
        check_finding(finding_item, f"Finding {finding_index}")
    return sorted(
        finding_items,
        key=lambda finding_item: (
            SEVERITY_ORDER[finding_item["severity"]],
            finding_item["path"],
            finding_item["line"],
        ),
    )


def load_diff_lines(pull_path):
    """Map each changed file to the lines that can hold a thread."""
    file_output = run_gh(
        "api", "--paginate", f"{pull_path}/files?per_page=100",
        "--jq", ".[] | {filename, patch}",
    )
    diff_line_map = {}
    for output_line in file_output.splitlines():
        changed_file = json.loads(output_line)
        patch_text = changed_file["patch"] or ""
        diff_line_map[changed_file["filename"]] = parse_patch_lines(patch_text)
    return diff_line_map


def parse_script_arguments():
    argument_parser = argparse.ArgumentParser(description=__doc__)
    argument_parser.add_argument("repo_name", help="owner/repo")
    argument_parser.add_argument("pull_number", type=int)
    argument_parser.add_argument("findings_path", help="path to the findings JSON file")
    argument_parser.add_argument(
        "--commit", dest="reviewed_commit", required=True, help="full SHA that was reviewed"
    )
    argument_parser.add_argument(
        "--post", dest="should_post", action="store_true", help="publish the review"
    )
    return argument_parser.parse_args()


def run_review():
    script_arguments = parse_script_arguments()
    reviewed_commit = script_arguments.reviewed_commit
    finding_items = load_findings(script_arguments.findings_path)
    pull_path = f"repos/{script_arguments.repo_name}/pulls/{script_arguments.pull_number}"

    head_commit = run_gh("api", pull_path, "--jq", ".head.sha").strip()
    if head_commit != reviewed_commit:
        sys.exit(f"The PR has new commits: reviewed {reviewed_commit}, head is {head_commit}")

    diff_line_map = load_diff_lines(pull_path)
    thread_items = []
    summary_lines = []
    for finding_item in finding_items:
        line_key = (finding_item["side"], finding_item["line"])
        has_thread = line_key in diff_line_map.get(finding_item["path"], ())
        issue_text = f"({finding_item['severity']}) - {finding_item['description']}"
        summary_line = f"{finding_item['path']}:{finding_item['line']} {issue_text}"
        summary_lines.append(f"- {summary_line}")
        print(f"[{'THREAD' if has_thread else 'MAIN COMMENT ONLY'}] {summary_line}")
        if has_thread:
            thread_body = issue_text
            if finding_item.get("detail"):
                thread_body += f"\n\n{finding_item['detail']}"
            thread_items.append({
                "path": finding_item["path"],
                "line": finding_item["line"],
                "side": finding_item["side"],
                "body": thread_body,
            })

    review_body = "\n".join(summary_lines) or "No issues found."
    print(f"\n--- Main comment ---\n{review_body}\n")

    if not script_arguments.should_post:
        print("Preview only. Nothing was posted.")
        return

    review_payload = {
        "commit_id": reviewed_commit,
        "event": "COMMENT",
        "body": review_body,
        "comments": thread_items,
    }
    review_url = run_gh(
        "api", "--method", "POST", f"{pull_path}/reviews", "--input", "-",
        "--jq", ".html_url", input_text=json.dumps(review_payload),
    )
    print(f"Posted: {review_url.strip()}")


if __name__ == "__main__":
    run_review()
