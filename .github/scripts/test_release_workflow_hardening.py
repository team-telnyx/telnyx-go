#!/usr/bin/env python3
"""Fleet release-workflow hardening regression tests."""
from __future__ import annotations

import unittest
from pathlib import Path

from release_pr_auto_merge import GateError, GateConfig, require_version_only_change


class ReleaseWorkflowHardeningTests(unittest.TestCase):
    def test_readiness_resolves_live_ci_head(self):
        import json
        import os
        import subprocess
        import tempfile
        import textwrap

        workflow = Path(".github/workflows/release-pr-readiness.yml").read_text()
        self.assertIn("workflow_run:", workflow)
        self.assertNotIn("pull_request_target:", workflow)
        script = textwrap.dedent(workflow.split("id: candidate", 1)[1].split("run: |", 1)[1].split("\n      - name:", 1)[0])
        repo = {"full_name": "team-telnyx/telnyx-go"}
        sha = "a" * 40
        ci = dict(event="pull_request", workflow_id=191834559, path=".github/workflows/ci.yml",
                  head_sha=sha, head_branch="feature", head_repository=repo, repository=repo,
                  status="completed", conclusion="success", pull_requests=[])
        pr = dict(number=42, state="open", base=dict(ref="main", repo=repo),
                  head=dict(sha=sha, ref="feature", repo=repo))
        with tempfile.TemporaryDirectory(dir=".") as tmp:
            root = Path(tmp).resolve()
            gh = root / "gh"
            gh.write_text('#!/bin/sh\nprintf "%s" "$PAGES"\n')
            gh.chmod(0o755)
            output = root / "out"
            event = root / "event"

            def check(run, prs, expected=None, *, error=None, **overrides):
                output.write_text("")
                event.write_text(json.dumps({"workflow_run": run}))
                env = dict(PATH=f"{root}:{os.environ['PATH']}", GITHUB_EVENT_PATH=str(event),
                           GITHUB_OUTPUT=str(output), GITHUB_REPOSITORY=repo["full_name"],
                           GITHUB_REF="refs/heads/main", GITHUB_REF_PROTECTED="true",
                           GITHUB_EVENT_NAME="workflow_run", PAGES=json.dumps(prs))
                env.update(overrides)
                result = subprocess.run(["bash", "-c", script], env=env, capture_output=True, text=True)
                if error:
                    self.assertEqual(result.stderr.strip(), error)
                    self.assertNotEqual(result.returncode, 0)
                    self.assertEqual(output.read_text(), "")
                else:
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertEqual(output.read_text().splitlines(),
                                     ["pr_number=42", f"head_sha={sha}", f"candidate={expected}"])

            check(ci, [[pr]], "false")
            bad_ci = "Unexpected CI run"
            for field, value, reason in [
                ("event", "push", bad_ci), ("workflow_id", 1, bad_ci), ("path", "wrong", bad_ci),
                ("head_sha", "b" * 40, "Stale or ambiguous head"), ("head_branch", "other", "Source mismatch"),
                ("head_repository", None, "Source mismatch"), ("conclusion", "failure", bad_ci),
            ]:
                check(dict(ci, **{field: value}), [[pr]], error=reason)
            check(ci, [[pr], [dict(pr, number=43)]], error="Stale or ambiguous head")
            check(ci, [[dict(pr, state="closed")]], error="Unexpected PR base or state")
            link = dict(number=42, head=dict(sha=sha))
            check(dict(ci, pull_requests=[link]), [[pr]], "false")
            for links in [[dict(link, number=43)], [dict(link, head=dict(sha="b" * 40))], [link, link]]:
                check(dict(ci, pull_requests=links), [[pr]], error="PR association mismatch")

            release = "release-please--branches--main"
            candidate = dict(pr, head=dict(pr["head"], ref=release))
            check(dict(ci, head_branch=release), [[candidate]], "true")
            fork = dict(full_name="other/telnyx-go")
            check(dict(ci, head_branch=release, head_repository=fork),
                  [[dict(candidate, head=dict(candidate["head"], repo=fork))]], error="Unexpected release source")

            dispatch = dict(GITHUB_EVENT_NAME="workflow_dispatch", INPUT_PR_NUMBER="42", INPUT_EXPECTED_HEAD=sha)
            check({}, [[candidate]], "true", **dispatch)
            check({}, [[pr]], error="Expected release PR", **dispatch)
            for key, value, message in [
                ("INPUT_PR_NUMBER", "43", "Expected release PR"),
                ("INPUT_EXPECTED_HEAD", "b" * 40, "Stale or ambiguous head"),
                ("GITHUB_REF_PROTECTED", "false", "Expected protected main"),
                ("GITHUB_REF", "refs/heads/ci/readiness-control", "Expected protected main"),
            ]:
                check({}, [[candidate]], error=message, **dict(dispatch, **{key: value}))

    def test_readiness_ci_and_concurrency(self):
        workflow = Path(".github/workflows/release-pr-readiness.yml").read_text()
        self.assertIn("group: release-pr-readiness-${{ github.event.workflow_run.head_sha || inputs.expected_head }}", workflow)
        self.assertIn("cancel-in-progress: false", workflow)
        ci = Path(".github/workflows/ci.yml").read_text()
        self.assertIn("python3 .github/scripts/test_release_workflow_hardening.py -v", ci)

    def test_mixed_manifests_allow_only_the_expected_version_field(self):
        cases: list[tuple[str, str, str, str]] = [
            ("toml-version", "version = \"4.179.0\"\ndependencies = [\"safe\"]\n", "version = \"4.178.0\"\ndependencies = [\"safe\"]\n", "4.179.0"),
            ("json-version", '{\n  "version": "7.20.0",\n  "dependencies": {}\n}\n', '{\n  "version": "7.19.0",\n  "dependencies": {}\n}\n', "7.20.0"),
            ("gradle-version", 'version = "6.92.0" // x-release-please-version\ndependencies {}\n', 'version = "6.91.0" // x-release-please-version\ndependencies {}\n', "6.92.0"),
        ]
        for kind, head, next_text, version in cases:
            with self.subTest(kind=kind):
                require_version_only_change(kind, head, next_text, version)
                with self.assertRaisesRegex(GateError, "changed outside its marked version field"):
                    require_version_only_change(kind, self._drift(kind, head), next_text, version)

    @staticmethod
    def _drift(kind: str, text: str) -> str:
        if kind == "toml-version":
            return text.replace("safe", "stale")
        if kind == "json-version":
            return text.replace('"dependencies": {}', '"dependencies": {"standardwebhooks": "^1.0.0"}')
        return text.replace("dependencies {}", 'dependencies { implementation("stale:dependency:1") }')

    def test_fleet_manifest_policy_is_fail_closed(self):
        expected: dict[str, tuple[dict[str, str], set[str]]] = {
            "team-telnyx/telnyx-python": ({"pyproject.toml": "toml-version"}, set()),
            "team-telnyx/telnyx-node": ({"package.json": "json-version"}, {"pnpm-lock.yaml"}),
            "team-telnyx/telnyx-java": ({"build.gradle.kts": "gradle-version"}, set()),
            "team-telnyx/telnyx-ruby": ({}, {"telnyx.gemspec"}),
            "team-telnyx/telnyx-php": ({}, {"composer.json", "composer.lock"}),
            "team-telnyx/telnyx-go": ({}, set()),
            "team-telnyx/telnyx-cli": ({}, set()),
        }
        for repository, (semantic, exact) in expected.items():
            with self.subTest(repository=repository):
                config = GateConfig.for_repository(repository)
                self.assertEqual(dict(config.version_only_files), semantic)
                for path in exact:
                    self.assertNotIn(path, config.release_files)

    def test_release_workflow_uses_verified_exact_tool_and_singleton_pr(self):
        workflow = Path(".github/workflows/release-please.yml").read_text()
        self.assertIn(".github/scripts/install_release_please.sh", workflow)
        self.assertNotIn("release-please@17\n", workflow)
        self.assertIn("expected exactly one open Release Please PR", workflow)
        self.assertIn('[ "$open_prs" -ne 1 ]', workflow)
        self.assertIn("Refusing to synchronize with $release_pr_count open Release Please PRs", workflow)
        self.assertNotIn('[ "$open_prs" -gt 0 ]', workflow)
        installer = Path(".github/scripts/install_release_please.sh").read_text()
        self.assertIn("17.11.2", installer)
        self.assertIn("we0+NgyHjvczxrilD6aujnRNuASd65Jem0dY5evevxSZvz8BnKnB/QRN3UzGA229fcV09lKCYbqeE9HgkXzGmA==", installer)
        self.assertIn("persist-credentials: false", workflow)
        self.assertIn("gh auth setup-git", workflow)
        self.assertIn("--force-with-lease", workflow)
        self.assertNotIn("git push --force origin", workflow)

    def test_auto_merge_workflow_can_only_attest(self):
        workflow = Path(".github/workflows/release-pr-auto-merge.yml").read_text()
        self.assertIn("--dry-run", workflow)
        self.assertNotIn('DRY_RUN="false"', workflow)
        self.assertNotIn("INPUT_DRY_RUN", workflow)
        self.assertNotIn("Attest exact head and merge normally", workflow)

    def test_auto_merge_gate_rejects_fork_heads_before_the_job_starts(self):
        workflow = Path(".github/workflows/release-pr-auto-merge.yml").read_text()
        gate = workflow.split("\n  gate:\n", 1)[1].split("\n    runs-on:", 1)[0]
        self.assertIn(
            "github.event.pull_request.head.repo.full_name == github.repository",
            gate,
        )


if __name__ == "__main__":
    unittest.main()
