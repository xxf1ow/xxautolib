import importlib.util
from pathlib import Path, PureWindowsPath
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch


ROOT = Path(__file__).resolve().parents[2]
DRIVER = ROOT / 'src/dependencies/gstreamer/1.28.9/build-gstreamer.py'


class GStreamerToolchainTests(unittest.TestCase):
    def test_windows_ports_and_host_tool_use_the_parent_v142_toolchain(self):
        spec = importlib.util.spec_from_file_location('gstreamer_driver', DRIVER)
        driver = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(driver)
        with tempfile.TemporaryDirectory(prefix='gstreamer toolchain ') as temporary:
            root = Path(temporary)
            registry = root / 'vcpkg'
            registry.mkdir()
            (registry / 'vcpkg.exe').touch()
            instance = PureWindowsPath("C:/Program Files/Microsoft Visual Studio/2022/Enterprise")
            config = SimpleNamespace(vcpkg=registry, work=root, sdk=None, binutils=None,
                                     msvc_toolset='v142', vs_instance=instance)
            with patch.object(driver, 'os', SimpleNamespace(name='nt')), patch.object(driver, 'run') as execute:
                driver.install_ports(config, {})
            triplet = (root / 'triplets/gst-x64-windows.cmake').read_text()
            self.assertIn('set(VCPKG_PLATFORM_TOOLSET v142)', triplet)
            self.assertIn(f"set(VCPKG_VISUAL_STUDIO_PATH [==[{instance}]==])", triplet)
            command = execute.call_args.args
            self.assertIn('pkgconf:gst-x64-windows', command)
            self.assertIn('--host-triplet=gst-x64-windows', command)


if __name__ == '__main__':
    unittest.main()
