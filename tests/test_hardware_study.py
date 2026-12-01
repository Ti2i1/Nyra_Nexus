import hashlib
from pathlib import Path
import tempfile
import unittest

from nexus import demo
from nexus.campaign import audit, metrics
from nexus.config import Settings
from nexus.git import Repository
from nexus.hardware import gpu_placement, model_files, summarize
from nexus.store import Store
from nexus.__main__ import worker


class HardwareStudyTests(unittest.TestCase):
    def test_hashes_ordered_split_model_and_requires_all_shards(self):
        with tempfile.TemporaryDirectory() as root:
            first = Path(root) / "model-00001-of-00002.gguf"
            second = Path(root) / "model-00002-of-00002.gguf"
            first.write_bytes(b"first")
            with self.assertRaises(FileNotFoundError):
                model_files(first)
            second.write_bytes(b"second")
            sizes = model_files(first)
            self.assertEqual([x["bytes"] for x in sizes], [5, 6])
            self.assertEqual(sizes[1]["sha256"], hashlib.sha256(b"second").hexdigest())

    def test_rates_keep_prompt_and_generation_separate_at_matching_depth(self):
        base = {"n_depth": 256, "avg_ts": 2.0, "stddev_ts": 1.0, "samples_ts": [1.0, 3.0]}
        pp = base | {"n_prompt": 128, "n_gen": 0}
        tg = base | {"n_prompt": 0, "n_gen": 16, "samples_ts": [1.0, 2.0]}
        rates = summarize([tg, pp | {"n_depth": 0}, pp], 128, 16, 256, 2)
        self.assertEqual(rates["prompt_processing"]["median_tokens_per_second"], 2.0)
        self.assertEqual(rates["generation"]["median_tokens_per_second"], 1.5)
        with self.assertRaises(ValueError):
            summarize([pp, tg | {"samples_ts": []}], 128, 16, 256, 2)

    def test_gpu_offload_requires_a_gpu_and_actual_layer_placement(self):
        cpu_log = ("load_tensors: layer  0 assigned to device CPU, is_swa = 0\n"
                   "load_tensors: layer  1 assigned to device CPU, is_swa = 0\n"
                   "load_tensors: offloaded 1/2 layers to GPU\n")
        self.assertEqual(gpu_placement([{"gpu_info": ""}], cpu_log), ({"CPU": 2}, False))
        gpu = [{"gpu_info": "RTX 2060 SUPER"}]
        self.assertEqual(gpu_placement(gpu, cpu_log), ({"CPU": 2}, False))
        gpu_log = cpu_log.replace("layer  1 assigned to device CPU", "layer  1 assigned to device CUDA0")
        self.assertEqual(gpu_placement(gpu, gpu_log), ({"CPU": 1, "CUDA0": 1}, True))

    def test_failed_and_late_work_reduces_production_rate(self):
        rows = [
            {"counted": True, "within_budget": True},
            {"counted": False, "within_budget": True},
            {"counted": False, "within_budget": False},
        ]
        report = metrics(rows, budget=600, elapsed=720, planned=4)
        self.assertEqual(report["verified_tasks_per_wall_hour"], 5.0)
        self.assertEqual(report["tasks_finished_after_budget"], 1)
        self.assertEqual(report["tasks_not_started"], 1)

    def test_audit_uses_exact_integration_head_and_leaves_no_worktree(self):
        with tempfile.TemporaryDirectory() as root:
            settings = Settings.load(demo.seed(Path(root) / "trial"))
            repo = Repository(settings)
            repo.initialize()
            base = repo.head()
            self.assertFalse(audit(settings, base, "duration-repair")["passed"])
            with Store(settings.state, settings.repo) as store:
                worker(settings, store, drain=True)
            head = repo.head()
            self.assertNotEqual(base, head)
            checked = audit(settings, head, "duration-repair")
            self.assertTrue(checked["passed"], checked["output"])
            self.assertEqual(checked["commit"], head)
            with self.assertRaises(ValueError):
                audit(settings, base, "duration-repair")
            self.assertEqual(repo._registered_worktrees(), {settings.repo})
