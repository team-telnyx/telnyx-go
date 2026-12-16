#!/usr/bin/env python3
"""Static safety contracts for the DOT-2061 Go phase-2 rollout."""
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


class ReleasePRGateWorkflowTests(unittest.TestCase):
    def test_control_dispatch(self):
        import json
        import os
        import textwrap
        from unittest.mock import patch

        workflow = (ROOT / ".github/workflows/release-pr-readiness.yml").read_text()
        self.assertIn("  bootstrap-231:", workflow)
        script = textwrap.dedent(workflow.split("shell: python\n        run: |\n")[1])
        repo = dict(full_name="team-telnyx/telnyx-go")
        sha = "08267327e97d330655c9ce1c7bd108d8ce78291e"
        base = "891777cd7bacf9c7ecd641d43ff3a8e604c4278e"
        env = dict(GITHUB_REPOSITORY=repo["full_name"], GITHUB_EVENT_NAME="workflow_dispatch",
                   GITHUB_REF="refs/heads/ci/readiness-control", GITHUB_REF_PROTECTED="true",
                   INPUT_PR_NUMBER="231", INPUT_EXPECTED_HEAD=sha, GITHUB_RUN_ID="123")
        pr = dict(number=231, state="open", head=dict(ref="ci/trusted-readiness", sha=sha, repo=repo),
                  base=dict(ref="main", sha=base, repo=repo))
        run = dict(id=49771294497, workflow_id=191834559, path=".github/workflows/ci.yml",
                   event="pull_request", status="completed", conclusion="success", repository=repo,
                   head_sha=sha, head_branch=pr["head"]["ref"], head_repository=repo, pull_requests=[pr])
        jobs = [dict(name=name, conclusion="success") for name in ("build", "lint", "test")]

        def check(error=None, *, inputs=env, ci=run, rows=jobs, pulls=None):
            pages = [[pr]] if pulls is None else pulls
            root = "repos/team-telnyx/telnyx-go"
            run_path = f"{root}/actions/runs/49771294497"
            reads = iter([
                (["gh", "api", run_path], ci),
                (["gh", "api", f"{run_path}/jobs?per_page=100"], dict(jobs=rows)),
                (["gh", "api", "--paginate", "--slurp", f"{root}/pulls?state=open&per_page=100"], pages),
            ])

            def read(args):
                expected, response = next(reads)
                self.assertEqual(args, expected)
                return json.dumps(response)

            with patch.dict(os.environ, inputs, clear=True), patch("subprocess.check_output",
                    side_effect=read), patch("subprocess.run") as publish:
                if error:
                    with self.assertRaisesRegex(SystemExit, error):
                        exec(script, {})
                    publish.assert_not_called()
                else:
                    exec(script, {})
                    self.assertIsNone(next(reads, None))
                    publish.assert_called_once()
                    args = publish.call_args.args[0]
                    self.assertIn(f"repos/team-telnyx/telnyx-go/statuses/{sha}", args)
                    self.assertIn("context=release-provenance", args)
                    self.assertIn("state=success", args)

        check()
        for field, value in [("GITHUB_REF", "refs/heads/main"), ("GITHUB_REF_PROTECTED", "false"),
                             ("INPUT_PR_NUMBER", "232"), ("INPUT_EXPECTED_HEAD", "a" * 40)]:
            check("Invalid dispatch", inputs=dict(env, **{field: value}))
        check("Invalid CI", ci=dict(run, conclusion="failure"))
        check("Invalid CI", ci=dict(run, pull_requests=[]))
        check("Invalid CI", ci=dict(run, head_sha="b" * 40))
        check("Unexpected PR", pulls=[[dict(pr, number=232)]])
        check("Missing successful jobs", rows=jobs[:-1])
        check("Ambiguous or stale", pulls=[[pr], [dict(pr, number=232)]])
        check("Unexpected PR", pulls=[[dict(pr, head=dict(pr["head"], ref="release-please--main"))]])
        check("Unexpected PR", pulls=[[dict(pr, base=dict(pr["base"], sha="b" * 40))]])

    def test_classifier_owns_every_full_ci_job(self):
        ci = (ROOT / ".github/workflows/ci.yml").read_text()
        self.assertIn("name: classify production CI", ci)
        self.assertIn("classify_production_ci.py --event-path", ci)
        self.assertEqual(ci.count("needs: classify-production-ci"), 3)
        self.assertEqual(ci.count("needs.classify-production-ci.outputs.run_full == 'true'"), 3)
        for name in ("name: lint", "name: build", "name: test"):
            self.assertIn(name, ci)
        for test in (
            "test_release_pr_auto_merge.py", "test_release_pr_ci_gate.py",
            "test_classify_production_ci.py", "test_validate_next_provenance.py",
            "test_verify_go_release.py", "test_dispatch_cli_release.py",
        ):
            self.assertIn(test, ci)

    def test_release_workflow_handoff_is_retried_and_observed(self):
        workflow = (ROOT / ".github/workflows/release-please.yml").read_text()
        self.assertIn("id: cli-handoff", workflow)
        self.assertIn("dispatch_cli_release.py", workflow)
        self.assertIn('--sdk-config-sha "$SDK_CONFIG_SHA"', workflow)
        self.assertIn("steps.cli-handoff.outputs.cli_run_url", workflow)

    def test_release_workflow_verifies_tag_and_module_after_release(self):
        workflow = (ROOT / ".github/workflows/release-please.yml").read_text()
        self.assertIn("name: Verify Go tag and module availability", workflow)
        self.assertIn("verify_go_release.py", workflow)
        self.assertIn('--version "$VERSION"', workflow)
        self.assertIn('--release-sha "$RELEASE_SHA"', workflow)
        self.assertNotIn("release-pr-auto-merge.yml", workflow)
        self.assertNotIn("Dispatch exact-head release PR gate", workflow)

    def test_next_readiness_is_lightweight_and_fail_closed(self):
        workflow = (ROOT / ".github/workflows/next-readiness.yml").read_text()
        self.assertIn("branches: [next]", workflow)
        self.assertIn("name: next-readiness", workflow)
        self.assertIn("validate_next_provenance.py", workflow)
        self.assertIn("--expected-next", workflow)
        self.assertIn("MERGE_TOKEN: ${{ secrets.SDK_WRITE_TOKEN }}", workflow)
        self.assertIn("persist-credentials: false", workflow)
        self.assertNotIn("go build", workflow)
        self.assertNotIn("scripts/test", workflow)
        self.assertNotIn("scripts/lint", workflow)

    def test_readiness_uses_trusted_policy_and_never_merges(self):
        workflow = (ROOT / ".github/workflows/release-pr-readiness.yml").read_text()
        self.assertIn("pull_request_target:", workflow)
        self.assertIn("ref: ${{ github.event.repository.default_branch || 'main' }}", workflow)
        self.assertIn("persist-credentials: false", workflow)
        self.assertIn("--expected-head", workflow)
        self.assertIn("--dry-run", workflow)
        self.assertNotIn("--merge", workflow)

    def test_readiness_publishes_exact_head_status_fail_closed(self):
        workflow = (ROOT / ".github/workflows/release-pr-readiness.yml").read_text()
        self.assertIn("context=release-provenance", workflow)
        self.assertIn("state=pending", workflow)
        self.assertIn("STATE=failure", workflow)
        self.assertIn('[ "$STATE" = success ]', workflow)
        self.assertIn("statuses: write", workflow)


if __name__ == "__main__":
    unittest.main()
