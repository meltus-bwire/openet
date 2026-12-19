"""Denoiser for the standalone Blender rendering pipeline."""

import os, sys

sys.path.insert(0, os.environ["OIDN"])
import numpy as np
import oidn

w, h = map(int, sys.argv[1:])
rgb = np.frombuffer(sys.stdin.buffer.read(), dtype=np.float32).reshape(h, w, 3).copy()
out = rgb.copy()
d = oidn.NewDevice()
oidn.CommitDevice(d)
f = oidn.NewFilter(d, "RT")
oidn.SetSharedFilterImage(f, "color", rgb, oidn.FORMAT_FLOAT3, w, h)
oidn.SetSharedFilterImage(f, "output", out, oidn.FORMAT_FLOAT3, w, h)
oidn.CommitFilter(f)
oidn.ExecuteFilter(f)
oidn.ReleaseFilter(f)
oidn.ReleaseDevice(d)
sys.stdout.buffer.write(out.tobytes())
