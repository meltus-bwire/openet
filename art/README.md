# Office assets

Every asset required to build the executable is already in web/. The rendering tools are optional.

## Room and camera

studio.py builds the room, furniture, monitor casings, laptop and lighting in Blender 4.3. Run these commands from the module root in a POSIX shell to regenerate the camera views.

```sh
VIEW=studio WIDTH=1600 SPP=24 NAME=studio blender -b --factory-startup -P art/studio.py
VIEW=mask WIDTH=1600 SPP=3 NAME=mask blender -b --factory-startup -P art/studio.py
VIEW=huddle WIDTH=1400 SPP=18 NAME=huddle blender -b --factory-startup -P art/studio.py
VIEW=shoulder WIDTH=1600 SPP=22 NAME=focus blender -b --factory-startup -P art/studio.py
```

The default destination is work/render. Set DEST to change it. The output PNGs use a 2:1 aspect ratio. Export them as WebP with the same base name and preserve the mask alpha channel. For example, `ffmpeg -i work/render/focus.png -vcodec libwebp -q:v 85 web/focus.webp` replaces the rear view. The optional external denoise.py helper expects NumPy and the oidn 0.2.1 Python module in the directory specified by OIDN. It writes an extra image ending in -rt.png.

The room has no baked-in brand. web/brand.js draws the company identity and supplies the wardrobe colors. The foreground matte places developers behind the desks and screens in the overview. If you change the camera, copy the printed PANEL coordinates of the three rear-view glass surfaces into web/monitors.js. These corners define the perspective transform for each clickable display. Use the POSITION coordinates to adjust web/office.js as needed.

## Character motion

The cast, coffee and stand sheets contain original AI-generated illustrations of adults. Each pair of sheets contains eight coordinated characters. backs.webp contains the corresponding rear views. The files in web/ are the actual application assets. The people are layered illustrations with separate motion for the head, blinking, lips, forearms, gestures and hands. No rigged full-body meshes are included. web/actors.js maps the layer positions and clothing. Preserve the character ordering if replacing artwork.

typing.py constructs hands from Blender geometry and renders six finger positions. web/office.js plays these poses over the keyboard with skin tone and shadow adjustments. To rebuild the typing sheet, use

```sh
blender -b --factory-startup -P art/typing.py
ffmpeg -framerate 5 -i work/render/typing%d.png -vf tile=2x3 -frames:v 1 -vcodec libwebp -q:v 75 -compression_level 6 web/typing.webp
```

The Geist font is bundled under the SIL Open Font License in web/Geist-LICENSE.txt.

## Office audio

The MP3 contains original scripted lines rendered with two synthetic English voices, af_heart and am_michael. The [Kokoro 82M v1.0 ONNX export](https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX) is published under Apache 2.0. Model weights and build dependencies are excluded from the release. The app uses Web Audio to play segments listed in web/lines.js.

To regenerate the clips, use a separate directory with Python 3.11 or later, kokoro-onnx 0.6.1, NumPy, ONNX Runtime and FFmpeg with libmp3lame. From the linked model repository download onnx/model_quantized.onnx, voices/af_heart.bin and voices/am_michael.bin into that directory using their base filenames. The generator checks their SHA-256 hashes. Run `python3 -P /path/to/bitcrew/art/voices.py` there. The safe path flag keeps Blender's typing.py separate from Python's typing module. The generator replaces web/voices.mp3 and web/lines.js as a pair. Keep the time index with its matching track since render durations can vary between builds.
