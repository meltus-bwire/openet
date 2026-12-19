"""Bitcrew's original miniature studio. Run in Blender 4.3 or newer, see README."""

import os, sys, math, random
from pathlib import Path
import bpy, bmesh
from math import sin, cos, radians, pi
from mathutils import Vector
from bpy_extras.object_utils import world_to_camera_view

random.seed(57)
D = bpy.data
bpy.ops.wm.read_factory_settings(use_empty=True)
sc = bpy.context.scene
sc.render.engine = "CYCLES"
sc.cycles.samples = int(os.getenv("SPP", "4"))
sc.cycles.max_bounces = 4
sc.cycles.diffuse_bounces = 2
sc.cycles.glossy_bounces = 2
sc.cycles.sample_clamp_indirect = 4
sc.cycles.use_denoising = False
sc.render.resolution_x = int(os.getenv("WIDTH", "840"))
sc.render.resolution_y = sc.render.resolution_x // 2
sc.render.resolution_percentage = 100
sc.render.image_settings.file_format = "PNG"
sc.render.image_settings.color_mode = "RGB"
sc.view_settings.view_transform = "AgX"
sc.view_settings.look = "AgX - Medium High Contrast"
sc.world = D.worlds.new("Sky")
sc.world.use_nodes = True
sc.world.node_tree.nodes["Background"].inputs[0].default_value = (0.48, 0.62, 1, 1)
sc.world.node_tree.nodes["Background"].inputs[1].default_value = 0.95
dst = Path(os.environ.get("DEST", "work/render")).absolute()
dst.mkdir(exist_ok=True, parents=True)


def color(h):
    return tuple((int(h[i : i + 2], 16) / 255) ** 2.2 for i in (0, 2, 4)) + (1,)


def mat(h, rough=0.39, metal=0, emit=0, grain=None):
    m = D.materials.new(h)
    m.use_nodes = True
    nodes = m.node_tree.nodes
    L = m.node_tree.links
    p = nodes["Principled BSDF"]
    p.inputs["Base Color"].default_value = color(h)
    p.inputs["Roughness"].default_value = rough
    p.inputs["Metallic"].default_value = metal
    if emit:
        p.inputs["Emission Color"].default_value = color(h)
        p.inputs["Emission Strength"].default_value = emit
    if grain:
        tx = nodes.new("ShaderNodeTexCoord")
        mult = nodes.new("ShaderNodeVectorMath")
        mult.operation = "MULTIPLY"
        mult.inputs[1].default_value = grain
        L.new(tx.outputs["Object"], mult.inputs[0])
        tex = nodes.new("ShaderNodeTexNoise")
        tex.inputs["Scale"].default_value = 2.3
        tex.inputs["Detail"].default_value = 4
        L.new(mult.outputs[0], tex.inputs[0])
        ramp = nodes.new("ShaderNodeValToRGB")
        for e, f, pos in zip(ramp.color_ramp.elements, [0.2, 1.25], [0.26, 0.78]):
            e.position = pos
            e.color = tuple(v * f for v in color(h)[:3]) + (1,)
        L.new(tex.outputs[0], ramp.inputs[0])
        L.new(ramp.outputs[0], p.inputs["Base Color"])
        bump = nodes.new("ShaderNodeBump")
        bump.inputs["Strength"].default_value = 0.14
        bump.inputs["Distance"].default_value = 0.0018
        L.new(tex.outputs[0], bump.inputs["Height"])
        L.new(bump.outputs[0], p.inputs["Normal"])
    return m


steel = mat("41434a", 0.27, 0.83)
black = mat("1a1c24", 0.38, 0.23)
chrome = mat("9da8bc", 0.22, 0.8)
ink = mat("0b1019", 0.21, 0.46)
ivory = mat("e4ddd4", 0.3)
pearl = mat("f3f2ff", 0.2, 0.22)
leather = mat("262a36", 0.6, grain=(46, 46, 46))
ash = mat("ae7348", 0.39, grain=(1, 21, 10))
oak = mat("dd9d62", 0.34, grain=(1, 33, 10))
walnut = mat("885131", 0.4, grain=(21, 17, 1))
wall = mat("444047", 0.88, grain=(0.5, 0.5, 0.5))
cream = mat("e6e0d6", 0.8)
glow = mat("ffd693", 0.3, 0, 5)
strip = mat("ffb366", 0.4, 0, 5)
neon = mat("f5edff", 0.4, 0, 3)
leaves = [mat(c, 0.39) for c in ("42683b", "739e4b", "2b5436", "5a853b", "3e6424")]
books = [
    mat(c, 0.64)
    for c in ("eedcb3", "cd7345", "263645", "29222c", "b39d8e", "eae8d7", "426065")
]
cache = {}


def mesh(shape):
    if shape in cache:
        return cache[shape]
    bm = bmesh.new()
    if shape == "box":
        bmesh.ops.create_cube(bm, size=1)
    if shape == "ball":
        bmesh.ops.create_uvsphere(bm, u_segments=20, v_segments=14, radius=1)
    if shape == "can":
        bmesh.ops.create_cone(
            bm, cap_ends=True, segments=32, radius1=1, radius2=1, depth=1
        )
    data = D.meshes.new(shape)
    bm.to_mesh(data)
    bm.free()
    cache[shape] = data
    return data


def obj(data, pos, parent=None, rot=(0, 0, 0)):
    o = D.objects.new("Part", data)
    sc.collection.objects.link(o)
    o.parent = parent
    o.location = pos
    o.rotation_euler = rot
    return o


def geom(data, p, scale, m, b=0, parent=None, rot=(0, 0, 0)):
    d = data.copy()
    for v in d.vertices:
        v.co = Vector(tuple(x * y for x, y in zip(v.co, scale)))
    for face in d.polygons:
        face.use_smooth = bool(b) or data.name == "ball"
    d.materials.append(m)
    o = obj(d, p, parent, rot)
    if b:
        bevel = o.modifiers.new("Round", "BEVEL")
        bevel.width = b
        bevel.segments = 3 if b < 0.04 else 8
        bevel.harden_normals = True
        o.modifiers.new("Normals", "WEIGHTED_NORMAL")
    return o


def box(p, d, m, b=0, parent=None, rot=(0, 0, 0)):
    return geom(mesh("box"), p, d, m, b, parent, rot)


def ball(p, d, m, parent=None):
    return geom(mesh("ball"), p, d, m, 0, parent)


def can(p, r, h, m, b=0, parent=None, rot=(0, 0, 0)):
    return geom(mesh("can"), p, (r, r, h), m, b, parent, rot)


def rod(a, b, r, m, parent=None):
    a, b = Vector(a), Vector(b)
    d = b - a
    o = can((a + b) / 2, r, d.length, m, 0, parent)
    o.rotation_euler = d.to_track_quat("Z", "Y").to_euler()
    return o


def light(p, t, power, col, size, mode="AREA", size2=None):
    d = D.lights.new("Lamp", mode)
    d.color = color(col)[:3]
    d.energy = power
    if mode == "AREA":
        d.shape = "DISK" if not size2 else "RECTANGLE"
        d.size = size
        if size2:
            d.size_y = size2
    elif mode == "SUN":
        d.angle = size
    else:
        d.shadow_soft_size = size
    return obj(d, p, None, (Vector(t) - Vector(p)).to_track_quat("-Z", "Y").to_euler())




def plant(p, s, parent=None, pot=cream):
    x, y, z = p
    group = obj(None, p, parent)
    can((0, 0, s * 0.125), s * 0.143, s * 0.25, pot, s * 0.018, group)
    can((0, 0, s * 0.25), s * 0.128, s * 0.012, black, 0, group)
    for j in range(19):
        a = j * 2.4
        r = s * random.uniform(0.07, 0.22)
        h = s * random.uniform(0.31, 0.83)
        tip = Vector((r * cos(a), r * sin(a), h))
        start = Vector((0, 0, s * 0.2))
        rod(start, tip, s * 0.0045, leaves[2], group)
        u = Vector((cos(a), sin(a), 0))
        v = Vector((-sin(a), cos(a), 0))
        verts = []
        faces = []
        w = s * random.uniform(0.045, 0.092)
        for i in range(8):
            k = i / 7
            mid = tip + u * k * 0.19 * s + Vector((0, 0, s * (k * 0.21 - k * k * 0.26)))
            for f in [-1, 0, 1]:
                verts.append(
                    tuple(
                        mid
                        + v * (math.sin(pi * k) * w * f)
                        + Vector((0, 0, abs(f) * s * 0.023))
                    )
                )
            if i:
                for t in [0, 1]:
                    q = 3 * i + t
                    faces.append((q - 3, q - 2, q + 1, q))
        d = D.meshes.new("Leaf")
        d.from_pydata(verts, [], faces)
        d.materials.append(random.choice(leaves))
        for poly in d.polygons:
            poly.use_smooth = True
        obj(d, (0, 0, 0), group)


def rack(x):
    y = 3.28
    box((x, 3.5, 1.57), (1.54, 0.16, 3.14), walnut)
    for X in (x - 0.75, x + 0.75):
        box((X, y, 1.57), (0.042, 0.49, 3.14), black)
    for j in range(6):
        z = 0.55 * j + 0.58
        box((x, y, z), (1.53, 0.46, 0.045), ash, 0.006)
        box((x, y - 0.18, z - 0.03), (1.4, 0.014, 0.012), strip)
        if j <= 4:
            light(
                (x, y - 0.075, z + 0.48), (x, 3.6, z), 9, "ffb469", 1.15, "AREA", 0.065
            )
            for i in range(10):
                h = random.uniform(0.21, 0.38)
                box(
                    (x + (-1) ** j * (0.22 + i * 0.048), y, z + 0.024 + h / 2),
                    (0.044, 0.24, h),
                    random.choice(books),
                    0.004,
                )
            if j % 2:
                plant((x + 0.36, y, z + 0.025), 0.47)
            else:
                for k in range(4):
                    box(
                        (x - 0.33, y, z + 0.05 + 0.05 * k),
                        (0.40, 0.247, 0.047),
                        random.choice(books),
                        0.006,
                        None,
                        (0, 0, k * 0.05),
                    )
                ball((x - 0.33, y, z + 0.31), (0.09, 0.09, 0.09), chrome)
    box((x, 3.18, 0.28), (1.46, 0.35, 0.56), ash, 0.018)


def room():
    # Smoked oak flooring and rear acoustic wall
    floor = [
        mat(h, 0.5, grain=(26, 0.8, 1))
        for h in ("80583f", "a47651", "a16e4d", "986848", "90634b", "926750")
    ]
    box((0, 0, -0.09), (11, 14, 0.16), black)
    for i in range(46):
        for j in range(3):
            box(
                ((i - 22.5) * 0.23, 4.76 - 4.45 * j - 0.72 * (i % 3), -0.025),
                (0.228, 4.445, 0.05),
                random.choice(floor),
                0.0016,
            )
    box((0, 3.73, 1.94), (3.6, 0.22, 4), black)
    for k in range(-24, 25):
        box((k * 0.072, 3.58, 1.93), (0.046, 0.12, 4), walnut, 0.004)
    for x in (-1.765, 1.765):
        box((x, 3.54, 1.9), (0.025, 0.07, 3.8), strip)
    # A lit wall receives the editable project sign at runtime.
    light((0, 3.42, 2), (0, 3.67, 2), 40, "c6b6ff", 1.55, "AREA", 0.29)
    # Side glazing
    for f in [-1, 1]:
        for k in range(4):
            box((f * (1.86 + k * 1.18), 3.65, 2), (0.072, 0.13, 4.2), black, 0.006)
        for k in range(7):
            box((f * 4.88, 3.5 - 1.35 * k, 2), (0.14, 0.065, 4.2), black, 0.005)
        for z in (0.16, 1.08, 3.28):
            box((f * 3.35, 3.64, z), (3.1, 0.12, 0.057), black)
            box((f * 4.88, 0, z), (0.13, 7.42, 0.057), black)
        box((f * 3.36, 3.55, 0.14), (3.15, 0.32, 0.28), black)
        box((f * 4.8, 0, 0.14), (0.35, 7.25, 0.28), black)
    # Skyline, with haze and lit windows
    towers = [
        mat(x, 0.45, 0.25, 0.44)
        for x in ("827781", "93a4b8", "8a98aa", "647387", "e0cabb", "b7a8a4")
    ]
    glass = [mat(x, 0.31, 0.36, 0.63) for x in ("aebdcf", "e6bc98", "526683", "8793ad")]
    for i in range(42):
        a = pi * (i / 41) - 0.05
        dist = random.uniform(12, 30)
        x = dist * cos(a)
        y = dist * sin(a)
        z = random.uniform(-5, 1.0) + 0.06 * dist
        w = random.uniform(1.3, 3.1)
        if i % 8 == 0:
            z += 3.5
        box((x, y, z - 11), (w, w, 22), random.choice(towers))
        box((x, y, z + 0.2), (w * 0.55, w * 0.6, 0.4), random.choice(towers))
        for j in range(24):
            box(
                (x, y, z - 0.25 - j * 0.74),
                (w + 0.035, w + 0.035, 0.39),
                random.choice(glass),
            )
        for j in range(5):
            box(
                (x + (j - 2) * w * 0.22, y, z - 9),
                (0.06, w + 0.06, 18),
                random.choice(towers),
            )
    # Cabinets, planted corners and a display shelf
    box((0, 3.20, 0.35), (3.47, 0.70, 0.65), black, 0.02)
    for k in range(6):
        box(((k - 2.5) * 0.57, 2.84, 0.35), (0.555, 0.06, 0.56), walnut, 0.009)
    box((0, 3.2, 0.70), (3.5, 0.77, 0.06), oak, 0.01)
    box((0, 3.49, 0.76), (3.36, 0.03, 0.03), strip)
    light((0, 3.4, 0.79), (0, 3.6, 1.4), 32, "ffb15c", 3, "AREA", 0.05)
    plant((-1.21, 3.14, 0.735), 0.78)
    for i in range(4):
        box(
            (0.72, 3.2, 0.755 + i * 0.046),
            (0.54, 0.37, 0.042),
            books[i],
            0.006,
            None,
            (0, 0, 0.065 * i),
        )
    can((1.22, 3.15, 0.88), 0.083, 0.3, chrome, 0.028)
    plant((-3.77, 2.42, 0), 2.28)
    plant((3.76, 2.64, 0), 2.1, pot=wall)
    plant((-3.73, -1.63, 0), 1.56, pot=black)
    plant((3.67, -1.64, 0), 1.44)
    rack(4.05)
    # Cool fill from the windows, warm pools of sunlight.
    light((-7, 3.6, 4.6), (0, 0, 0), 6.3, "ffc586", 0.072, "SUN")
    light((-4.54, 1, 2.44), (0, -1, 1), 260, "ffe3b9", 4, "AREA", 2.7)
    light((4.48, 0, 2.96), (0, 0, 0.7), 260, "99bfff", 3, "AREA", 3)
    light((0, -3.9, 4.6), (0, 0, 1), 260, "dce4ff", 5, "AREA", 3)
    light((0, 1, 3.75), (0, 0, 0.4), 155, "ffcfb3", 3)
    box((0, 1, 4.12), (10, 6, 0.20), wall)
    for x in [-2.18, 2.18]:
        for y in [0.7, 2.6]:
            rod((x, y, 4), (x, y, 3.08), 0.01, black)
        box((x, 1.65, 3.09), (0.07, 2.4, 0.095), black, 0.012)
        box((x, 1.65, 3.038), (0.06, 2.4, 0.012), neon)


panels = []

def station(x, y, angle):
    root = obj(None, (x, y, 0), None, (0, 0, radians(angle)))
    sign = 1 if angle > 0 else -1
    if mask:
        # Keep a desktop matte for the two rows of desks.
        first = len(sc.objects)
    for f in [-1, 1]:
        for b in [-1.095, -0.36]:
            box((f * 0.888, b, 0.384), (0.056, 0.056, 0.748), black, 0.009, root)
        box((f * 0.888, -0.726, 0.035), (0.058, 0.796, 0.055), black, 0.007, root)
    box((0, -0.727, 0.724), (1.89, 0.826, 0.04), black, 0.009, root)
    box((0, -0.727, 0.759), (2, 0.858, 0.056), oak, 0.012, root)
    box((0, -0.703, 0.791), (1.01, 0.596, 0.01), leather, 0.005, root)
    box((0, -0.505, 0.805), (0.46, 0.152, 0.018), ivory, 0.008, root)
    for j in range(5):
        for i in range(15):
            box(
                ((i - 7) * 0.029, -0.56 + j * 0.027, 0.818),
                (0.024, 0.022, 0.008),
                cream,
                0.002,
                root,
            )
    ball((0.326, -0.5, 0.814), (0.04, 0.065, 0.026), ivory, root)
    # Widescreen monitor with a bottom stand. Export the corners
    # of the engineer-facing glass for the live editor projection in web/.
    tower = obj(None, (sign * 0.495, -0.913, 0.79), root, (0, 0, radians(sign * 3)))
    panels.append((tower, -0.41, 0.395, 0.232, 0.031))
    box((0, 0, 0.011), (0.275, 0.189, 0.013), steel, 0.005, tower)
    box((0, 0, 0.084), (0.077, 0.049, 0.16), steel, 0.009, tower)
    box((0, 0, 0.390), (0.86, 0.056, 0.514), black, 0.018, tower)
    display=mat("629cf3",.34,.4,1.6)
    box((0, 0.028, 0.395), (0.82, 0.006, 0.464), display, 0.003, tower)
    box((0,-.029,.35),(.72,.04,.296),steel,.018,tower)
    box((0,-.052,.204),(.08,.046,.36),black,.008,tower)
    box((0,-.078,.339),(.10,.012,.126),chrome,.005,tower)
    for f in (-1,1):
        box((f*.22,-.051,.421),(.206,.005,.007),display,0,tower)
        for slot in range(13):
            box((f*(.104+.02*slot),-.05,.246),(.01,.003,.035),black,0,tower)
    box((0.364, -0.029, 0.144), (0.022, 0.003, 0.005), neon, 0, tower)
    # Portrait terminal on an articulated arm.
    second = obj(None, (sign * 1.132, -0.87, 0.79), root, (0, 0, radians(sign*6)))
    panels.append((second, -0.159, 0.432, 0.28, 0.031))
    rod((sign*.826,-1.027,.79), (sign*.826,-1.027,1.2),.022,steel,root)
    rod((sign*.826,-1.027,1.2), (sign*1.132,-.985,1.2),.022,steel,root)
    box((0,0,.43), (.353,.056,.6),black,.012,second)
    box((0,.028,.432), (.318,.006,.56),display,.003,second)
    box((0,-.033,.431),(.245,.03,.323),steel,.013,second)
    box((0,-.05,.49),(.012,.004,.122),display,0,second)
    # Open laptop on the near return, showing the work queue.
    laptop = obj(None,(-sign*.414,-.86,.806),root,(0,0,pi+radians(-sign*16)))
    box((0,0,0),(.415,.268,.018),chrome,.008,laptop)
    box((0,.034,.011),(.366,.133,.006),black,.004,laptop)
    box((0,-.08,.01),(.136,.072,.004),steel,.002,laptop)
    for j in range(5):
        for i in range(13):
            box((.027*(i-6),.085-.025*j,.015),(.024,.022,.003),steel,0,laptop)
    lid = obj(None,(0,.125,.008),laptop,(-.26,0,0))
    box((0,0,.128),(.415,.016,.264),steel,.009,lid)
    box((0,-.008,.135),(.391,.003,.227),display,.002,lid)
    box((0,.01,.125),(.036,.004,.036),neon,.002,lid,(0,pi/4,0))
    panels.append((lid,.1955,.135,.1135,-.0095))
    # Ceramic mug, a plant, articulated desk lamp
    u = -sign
    can((u * 0.667, -0.493, 0.852), 0.061, 0.127, cream, 0.009, root)
    can((u * 0.667, -0.493, 0.916), 0.052, 0.002, black, 0, root)
    plant((u * 0.861, -0.953, 0.786), 0.30, root)
    can((u * 0.80, -0.584, 0.793), 0.092, 0.018, black, 0.005, root)
    rod((u * 0.8, -0.584, 0.804), (u * 0.819, -0.613, 1.27), 0.014, steel, root)
    rod((u * 0.819, -0.613, 1.27), (u * 0.609, -0.618, 1.34), 0.017, steel, root)
    can((u * 0.598, -0.618, 1.308), 0.083, 0.10, black, 0.014, root, (0, u * 0.2, 0))
    can((u * 0.591, -0.618, 1.255), 0.075, 0.01, glow, 0, root, (0, u * 0.2, 0))
    v = Vector((u * 0.59, -0.618, 1.22))
    v.rotate(root.rotation_euler)
    v += root.location
    light(v, v - Vector((0, 0, 0.3)), 3.3, "ffaf5d", 0.065, "POINT")
    if mask:
        layer = maskColors[int(y < 0)]
        for o in list(sc.objects)[first:]:
            if o.type == "MESH":
                o.data.materials[0] = layer
    return (x, y, 1.732)


cam = D.cameras.new("Camera")
view = os.getenv("VIEW", "studio")
meeting = view == "huddle"
mask = view == "mask"
if not mask:
    room()
else:
    sc.render.film_transparent = True
    sc.render.image_settings.color_mode = "RGBA"
    sc.view_settings.view_transform = "Standard"
    sc.view_settings.look = "None"
    sc.cycles.max_bounces = 0
    maskColors = [mat("ff0000", 0.5, 0, 2), mat("00ff00", 0.5, 0, 2)]
if view=="shoulder":
    box((0,-2.79,1.83),(12,.18,3.8),wall)
    for j in range(54):
        box((.11*j,-2.67,1.83),(.065,.10,3.8),walnut,.009)
    box((2.48,-2.61,1.66),(5.2,.035,.022),strip)
    light((2,-2.54,1.65),(2,-2.75,1.82),32,"ffc895",3,"AREA",.17)
    plant((4.18,-2.08,0),2.16)
    box((2.2,-2.28,.47),(3.2,.54,.91),black,.04)
    box((2.2,-2.28,.958),(3.24,.62,.066),oak,.009)
    plant((2.09,-2.29,.994),.68)
    coords=[station(2.23,-.76,-39)]
    a=radians(-39)
    def local(x,y,z):
        return (2.23+x*cos(a)-y*sin(a),-.76+x*sin(a)+y*cos(a),z)
    place=local(-.57,.85,1.68)
    target=local(-.35,-.85,1.12)
    cam.lens=25.5
elif meeting:
    place = (0, -6.4, 2.32)
    target = (0, 1.9, 1.13)
    cam.lens = 41
    coords = [(x, 0.04, 1.8) for x in (-1.97, -1.23, 1.23, 1.97)]
else:
    place = (0, -8.00, 4.88)
    target = (0, 0.06, 0.89)
    cam.lens = 33.3
    coords = [
        station(*seat)
        for seat in (
            (-1.72, 1.80, 34),
            (1.72, 1.80, -34),
            (-2.23, -0.76, 39),
            (2.23, -0.76, -39),
        )
    ]
sc.camera = obj(
    cam,
    place,
    None,
    (Vector(target) - Vector(place)).to_track_quat("-Z", "Y").to_euler(),
)
sc.camera.data.clip_end = 200
bpy.context.view_layer.update()
for panel, w, center, h, depth in panels:
    corners = []
    for u, v in ((-1,1), (1,1), (1,-1), (-1,-1)):
        point = panel.matrix_world @ Vector((u*w,depth,center+v*h))
        q = world_to_camera_view(sc, sc.camera, point)
        corners.append([round(q.x * 1600, 1), round((1 - q.y) * 800, 1)])
    print("PANEL", corners, flush=True)
for x, y, z in coords:
    print(
        "POSITION",
        [
            tuple(
                round(v, 4)
                for v in world_to_camera_view(sc, sc.camera, Vector((x, y, h)))
            )
            for h in (z, 1.32, 0.79, 0)
        ],
        flush=True,
    )
name = os.getenv("NAME", "draft")
sc.render.filepath = str(dst / (name + ".png"))
if not os.getenv("RESUME"):
    bpy.ops.render.render(write_still=True)
# Render denoising on systems where the bundled Cycles build omits OIDN.
if os.getenv("OIDN") and not mask:
    import numpy as np
    import subprocess

    a = D.images.load(sc.render.filepath)
    w, h = a.size[:]
    raw = np.empty(w * h * 4, dtype=np.float32)
    a.pixels.foreach_get(raw)
    rgb = raw.reshape(h, w, 4)[:, :, :3].copy()
    go = subprocess.run(
        ["python3", str(Path(__file__).with_name("denoise.py")), str(w), str(h)],
        input=rgb.tobytes(),
        stdout=subprocess.PIPE,
        check=True,
    )
    out = np.frombuffer(go.stdout, dtype=np.float32).reshape(h, w, 3)
    raw.reshape(h, w, 4)[:, :, :3] = out * 0.93 + rgb * 0.07
    a.pixels.foreach_set(raw)
    a.filepath_raw = str(dst / (name + "-rt.png"))
    a.file_format = "PNG"
    a.save()
