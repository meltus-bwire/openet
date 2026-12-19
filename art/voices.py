import hashlib
import json
from pathlib import Path
import subprocess
import tempfile

import numpy as np
import onnxruntime as rt
from kokoro_onnx import Kokoro

ENCODING_UTF_8 = "utf-8"
INFERENCE_SESSION_MODEL_QUANTIZED_ONNX = "model_quantized.onnx"
KEY_MAN = "man"
KEY_TEXT = "text"
KEY_WOMAN = "woman"
MAIN_INDENT = 2
MAIN_INTRA_OP_NUM_THREADS = 2
MAIN_MAX_LIMIT = 0.01
MAIN_MAX_NUMERATOR = .88
MAIN_PAD_ARGUMENT_2_X = 2400
MAIN_PAD_ARGUMENT_2_Y = 3600
MAIN_RESHAPE_ARGUMENT_3 = 256
MAIN_ROUND_ARGUMENT_2 = 5
MAIN_ROUND_ARGUMENT_2_2 = 2
MAIN_SPEED = 1.04
MAIN_SR_LIMIT = 24000
MAN_AM_MICHAEL = "am_michael"
PARENTS_WEB = "web"
PATH_VOICES_NPZ = "voices.npz"
PROVIDERS_CPUEXECUTION_PROVIDER = "CPUExecutionProvider"
REPLACE_MACHINE = "machine."
REPLACE_WI_FI = "Wi-Fi"
RUN_1 = "1"
RUN_1_2 = "-1"
RUN_24000 = "24000"
RUN_32K = "32k"
RUN_AC = "-ac"
RUN_AR = "-ar"
RUN_B_A = "-b:a"
RUN_CODEC_A = "-codec:a"
RUN_ERROR = "error"
RUN_F = "-f"
RUN_F32LE = "f32le"
RUN_FFMPEG = "ffmpeg"
RUN_I = "-i"
RUN_LIBMP3LAME = "libmp3lame"
RUN_MAP_METADATA = "-map_metadata"
RUN_PIPE_0 = "pipe:0"
RUN_V = "-v"
RUN_Y = "-y"
WEB_LINES_JS = "lines.js"
WEB_VOICES_MP3 = "voices.mp3"
WOMAN_AF_HEART = "af_heart"


WEB = Path(__file__).resolve().parents[1] / PARENTS_WEB
HASHES = {
    "model_quantized.onnx": "fbae9257e1e05ffc727e951ef9b9c98418e6d79f1c9b6b13bd59f5c9028a1478",
    "af_heart.bin": "d583ccff3cdca2f7fae535cb998ac07e9fcb90f09737b9a41fa2734ec44a8f0b",
    "am_michael.bin": "1d1f21dd8da39c30705cd4c75d039d265e9bc4a2a93ed09bc9e1b1225eb95ba1",
}
LINES = {
    "test": "Your office audio is working. Let's get started!",
    "talk0": "Apparently someone named the Wi-Fi ‘It works on my machine’.",
    "talk1": "That explains why it only connects at one desk.",
    "talk2": "Did you hear the new release has a secret dark theme?",
    "talk3": "I heard it switches on after the third espresso.",
    "coffee0": "Coffee refill before the next sprint?",
    "coffee1": "Count me in. I’ll grab the mugs.",
    "coffee2": "Who found those cinnamon rolls?",
    "coffee3": "The last one’s by the espresso machine.",
    "idle": "I'm available for a task.",
    "running": "I'm working on my task now.",
    "review": "My changes are ready for review.",
    "done": "I've finished my task.",
    "queued": "My next task is in the queue.",
    "failed": "I'm blocked on this task.",
    "plan": "I'm working on the authentication flow.",
    "signin": "I'm building the sign-in page.",
    "session": "The session endpoints are ready for review.",
    "password": "Up next, testing the password reset.",
}


def main():
    for filename, digest in HASHES.items():
        if hashlib.sha256(Path(filename).read_bytes()).hexdigest() != digest:
            raise ValueError("Unexpected input file " + filename)
    options = rt.SessionOptions()
    options.intra_op_num_threads = MAIN_INTRA_OP_NUM_THREADS
    options.inter_op_num_threads = 1
    session = rt.InferenceSession(INFERENCE_SESSION_MODEL_QUANTIZED_ONNX, options, providers=[PROVIDERS_CPUEXECUTION_PROVIDER])
    voices = {KEY_WOMAN: WOMAN_AF_HEART, KEY_MAN: MAN_AM_MICHAEL}
    table = {key: {KEY_TEXT: line} for key, line in LINES.items()}
    audio = []
    offset = 0
    with tempfile.TemporaryDirectory() as tmp:
        archive = str(Path(tmp) / PATH_VOICES_NPZ)
        np.savez(archive, **{voice_name: np.fromfile(voice_name + ".bin", np.float32).reshape(-1, 1, MAIN_RESHAPE_ARGUMENT_3)
                             for voice_name in voices.values()})
        tts = Kokoro.from_session(session, archive)
        for gender, name in voices.items():
            for key, line in LINES.items():
                phrase = line.replace("‘", "").replace("’", "'").replace("machine'.", REPLACE_MACHINE)
                phrase = phrase.replace(REPLACE_WI_FI, "why fi")
                samples, sr = tts.create(phrase, voice=name, speed=MAIN_SPEED)
                if sr != MAIN_SR_LIMIT or np.max(np.abs(samples)) < MAIN_MAX_LIMIT:
                    raise ValueError(key)
                samples = samples * (MAIN_MAX_NUMERATOR / np.max(np.abs(samples)))
                chunk = np.pad(samples, (MAIN_PAD_ARGUMENT_2_X, MAIN_PAD_ARGUMENT_2_Y))
                audio.append(chunk)
                table[key][gender] = [round(offset / sr, MAIN_ROUND_ARGUMENT_2), round(len(chunk) / sr, MAIN_ROUND_ARGUMENT_2)]
                offset += len(chunk)
                print(key, name, round(len(chunk) / sr, MAIN_ROUND_ARGUMENT_2_2), flush=True)
    subprocess.run([RUN_FFMPEG, RUN_V, RUN_ERROR, RUN_Y, RUN_F, RUN_F32LE, RUN_AR, RUN_24000, RUN_AC, RUN_1,
                    RUN_I, RUN_PIPE_0, RUN_CODEC_A, RUN_LIBMP3LAME, RUN_B_A, RUN_32K, RUN_MAP_METADATA, RUN_1_2,
                    str(WEB / WEB_VOICES_MP3)], input=np.concatenate(audio).astype("<f4").tobytes(), check=True)
    (WEB / WEB_LINES_JS).write_text("const Lines = " +
                                  json.dumps(table, ensure_ascii=False, indent=MAIN_INDENT) + ";\n", encoding=ENCODING_UTF_8)


if __name__ == "__main__":
    main()
