"""Six original keyframed poses at the reverse camera's keyboard.
Run with Blender in background mode. Composite with the JS material palette.
"""
import bpy as b, os
from mathutils import Vector
from math import sin, cos, pi
from pathlib import Path

b.ops.wm.read_factory_settings(use_empty=True)
s = b.context.scene
s.render.engine = "CYCLES"
s.cycles.samples = int(os.getenv("SPP","8"))
s.cycles.max_bounces = 2
s.cycles.use_denoising = False
s.render.resolution_x = 480
s.render.resolution_y = 252
s.render.resolution_percentage=100
s.render.film_transparent=True
s.render.image_settings.color_mode="RGBA"
s.world=b.data.worlds.new("Room")
s.world.color=(.3,.36,.48)
dst = Path(os.environ.get("DEST","work/render")).absolute()
dst.mkdir(exist_ok=True,parents=True)
def mat(rgb):
    m=b.data.materials.new("skin")
    m.use_nodes=True
    p=m.node_tree.nodes.get("Principled BSDF")
    p.inputs["Base Color"].default_value=(*rgb,1)
    p.inputs["Roughness"].default_value=.54
    return m
skin=mat((.57,.266,.14))
nail=mat((.68,.35,.238))
b.ops.object.camera_add(location=(0,-.7,.75))
cam=b.context.object
s.camera=cam
cam.data.type="ORTHO"
cam.data.ortho_scale=.48
cam.rotation_euler=(Vector((0,0,0))-cam.location).to_track_quat('-Z','Y').to_euler()
for loc,power,hue in [((-.6,.42,.48),12,(1,.73,.52)),((.4,.28,.56),8,(.7,.83,1)),((.1,-.56,.36),4,(1,.81,.73))]:
    b.ops.object.light_add(type="AREA",location=loc)
    l=b.context.object
    l.data.energy=power
    l.data.color=hue
    l.data.size=.52
    l.rotation_euler=(-l.location).to_track_quat('-Z','Y').to_euler()
def link(start,end,r1,r2):
    a,c=Vector(start),Vector(end)
    b.ops.mesh.primitive_cone_add(vertices=14,radius1=r1,radius2=r2,depth=(c-a).length,location=(a+c)/2)
    obj=b.context.object
    obj.rotation_euler=(c-a).to_track_quat('Z','Y').to_euler()
def joint(p,xyz):
    b.ops.mesh.primitive_uv_sphere_add(segments=18, ring_count=12,location=p)
    b.context.object.scale=xyz

for frame in range(6):
    for side in [-1,1]:
        def point(x,y,z):
            # Fan the fingers from the palm, then rotate the wrist toward the keys.
            return ((side*(80+x-0.17*y)+.26*y)*.001,(y-30)*.001,z*.001)
        down=[-1,0,2,1,3,4][frame]
        wrist=point(4,-62,34)
        link(point(20,-320,20),wrist,.056,.033)
        joint(wrist,(.034,.046,.028))
        joint(point(0,-20,39),(.047,.064,.024))
        joint(point(0,2,41),(.046,.037,.024))
        tips=[]
        for i in range(4):
            x=(-30,-10,10,30)[i]
            l=[1,1.09,1.01,.83][i]
            r=[.0102,.0105,.0098,.0084][i]
            f=(1 if down==i else 0)
            points=[point(x,2,44),point(x*1.14,36*l+3*f,48-12*f),point(x*1.32,59*l+5*f,36-18*f),point(x*1.47,71*l+8*f,16-14*f)]
            for j,v in enumerate(points):
                radius=r*(1-.09*j)
                joint(v,(radius,radius,radius))
                if j:link(points[j-1],v,radius+.001,radius)
            tips.append(points[-1])
        f=down==4
        thumb=[point(-27,-35,31),point(-45,-9,23),point(-55,8,11-4*f),point(-63,28,8-6*f)]
        for j,v in enumerate(thumb):
            radius=.020-j*.0034
            joint(v,(radius,radius,radius))
            if j:link(thumb[j-1],v,radius+.0034,radius)
        b.ops.object.select_all(action="DESELECT")
        for obj in s.objects:
            if obj.type=="MESH" and not obj.data.materials:obj.select_set(True)
        b.ops.object.join()
        hand=b.context.object
        b.ops.object.transform_apply(location=True,rotation=True,scale=True)
        hand.data.remesh_voxel_size=.002
        b.ops.object.voxel_remesh()
        mod=hand.modifiers.new("Soften","SMOOTH")
        mod.factor=.64
        mod.iterations=4
        hand.data.materials.append(skin)
        b.ops.object.shade_smooth()
    s.render.filepath=str(dst/("typing%d.png"%frame))
    b.ops.render.render(write_still=True)
    for o in list(s.objects):
        if o.type=="MESH":b.data.objects.remove(o,do_unlink=True)
