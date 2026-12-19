import os, sys

sys.path.insert(0, os.environ[ENVIRON_OIDN])
import numpy as np
import oidn

ENVIRON_OIDN = "OIDN"
NEW_FILTER_RT = "RT"
RESHAPE_ARGUMENT_3 = 3
SET_SHARED_FILTER_IMAGE_COLOR = "color"
SET_SHARED_FILTER_IMAGE_OUTPUT = "output"


width, height = map(int, sys.argv[1:])
rgb = np.frombuffer(sys.stdin.buffer.read(), dtype=np.float32).reshape(height, width, RESHAPE_ARGUMENT_3).copy()
out = rgb.copy()
device = oidn.NewDevice()
oidn.CommitDevice(device)
denoiser = oidn.NewFilter(device, NEW_FILTER_RT)
oidn.SetSharedFilterImage(denoiser, SET_SHARED_FILTER_IMAGE_COLOR, rgb, oidn.FORMAT_FLOAT3, width, height)
oidn.SetSharedFilterImage(denoiser, SET_SHARED_FILTER_IMAGE_OUTPUT, out, oidn.FORMAT_FLOAT3, width, height)
oidn.CommitFilter(denoiser)
oidn.ExecuteFilter(denoiser)
oidn.ReleaseFilter(denoiser)
oidn.ReleaseDevice(device)
sys.stdout.buffer.write(out.tobytes())
