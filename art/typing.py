import bpy, os
from mathutils import Vector
from math import sin, cos, pi
from pathlib import Path

ACTION_DESELECT = "DESELECT"
COLOR_MODE_RGBA = "RGBA"
COLOR_X = .3
COLOR_Y = .36
COLOR_Z = .48
DOWN_LIMIT = 4
ENGINE_CYCLES = "CYCLES"
FACTOR = .64
F_FACTOR = 3
F_FACTOR_2 = 12
F_FACTOR_3 = 5
F_FACTOR_4 = 18
F_FACTOR_5 = 8
F_FACTOR_6 = 14
F_FACTOR_7 = 4
F_FACTOR_8 = 6
GETENV_8 = "8"
GETENV_SPP = "SPP"
GET_DEST = "DEST"
GET_WORK_RENDER = "work/render"
INDEX_3 = 2
INDEX_5 = 3
INDEX_6 = 4
INDEX_W = 30
INDEX_W_2 = .83
INDEX_W_3 = .0084
INDEX_X = 30
INDEX_X_2 = .0102
INDEX_Y = 10
INDEX_Y_2 = 1.09
INDEX_Y_3 = .0105
INDEX_Z = 10
INDEX_Z_2 = 1.01
INDEX_Z_3 = .0098
INPUTS_ROUGHNESS = "Roughness"
ITERATIONS = 4
JOINT_ARGUMENT_2_X = .034
JOINT_ARGUMENT_2_X_2 = .047
JOINT_ARGUMENT_2_X_3 = .046
JOINT_ARGUMENT_2_Y = .046
JOINT_ARGUMENT_2_Y_2 = .064
JOINT_ARGUMENT_2_Y_3 = .037
JOINT_ARGUMENT_2_Z = .028
JOINT_ARGUMENT_2_Z_2 = .024
JOINT_RING_COUNT = 12
JOINT_SEGMENTS = 18
J_FACTOR = .09
J_FACTOR_2 = .0034
LINK_ARGUMENT_3 = .056
LINK_ARGUMENT_4 = .033
LINK_DIVISOR = 2
LINK_VERTICES = 14
LOCATION_Y = .7
LOCATION_Z = .75
L_FACTOR = 36
L_FACTOR_2 = 59
L_FACTOR_3 = 71
MAT_ARGUMENT_1_X = .57
MAT_ARGUMENT_1_X_2 = .68
MAT_ARGUMENT_1_Y = .266
MAT_ARGUMENT_1_Y_2 = .35
MAT_ARGUMENT_1_Z = .14
MAT_ARGUMENT_1_Z_2 = .238
MAT_DEFAULT_VALUE = .54
MAX_BOUNCES = 2
NEW_ROOM = "Room"
NEW_SKIN = "skin"
NEW_SMOOTH = "SMOOTH"
NEW_SOFTEN = "Soften"
OFFSET = 48
OFFSET_2 = 36
OFFSET_3 = 16
OFFSET_4 = 11
OFFSET_5 = 8
OFFSET_6 = .020
ORTHO_SCALE = .48
POINT_ARGUMENT_1 = 4
POINT_ARGUMENT_1_2 = 20
POINT_ARGUMENT_1_3 = 27
POINT_ARGUMENT_1_4 = 45
POINT_ARGUMENT_1_5 = 55
POINT_ARGUMENT_1_6 = 63
POINT_ARGUMENT_2 = 62
POINT_ARGUMENT_2_2 = 320
POINT_ARGUMENT_2_3 = 20
POINT_ARGUMENT_2_4 = 2
POINT_ARGUMENT_2_5 = 35
POINT_ARGUMENT_2_6 = 9
POINT_ARGUMENT_2_7 = 8
POINT_ARGUMENT_2_8 = 28
POINT_ARGUMENT_3 = 34
POINT_ARGUMENT_3_2 = 20
POINT_ARGUMENT_3_3 = 39
POINT_ARGUMENT_3_4 = 41
POINT_ARGUMENT_3_5 = 44
POINT_ARGUMENT_3_6 = 31
POINT_ARGUMENT_3_7 = 23
POINT_FACTOR = .001
POINT_X_OFFSET = 80
POINT_Y_FACTOR = 0.17
POINT_Y_FACTOR_2 = .26
POINT_Y_OFFSET = 30
POINT_Z_FACTOR = .001
RADIUS_OFFSET = .001
RADIUS_OFFSET_2 = .0034
RANGE_ARGUMENT_1 = 6
RANGE_ARGUMENT_1_2 = 4
REMESH_VOXEL_SIZE = .002
RESOLUTION_PERCENTAGE = 100
RESOLUTION_X = 480
RESOLUTION_Y = 252
SIZE = .52
TO_TRACK_QUAT_Y = 'Y'
TO_TRACK_QUAT_Z = '-Z'
TO_TRACK_QUAT_Z_2 = 'Z'
TYPE_AREA = "AREA"
TYPE_MESH = "MESH"
TYPE_ORTHO = "ORTHO"
VALUE_X_X_X = .6
VALUE_X_X_Y = .42
VALUE_X_X_Z = .48
VALUE_X_Y = 12
VALUE_X_Z_Y = .73
VALUE_X_Z_Z = .52
VALUE_Y_X_X = .4
VALUE_Y_X_Y = .28
VALUE_Y_X_Z = .56
VALUE_Y_Y = 8
VALUE_Y_Z_X = .7
VALUE_Y_Z_Y = .83
VALUE_Z_X_X = .1
VALUE_Z_X_Y = .56
VALUE_Z_X_Z = .36
VALUE_Z_Y = 4
VALUE_Z_Z_Y = .81
VALUE_Z_Z_Z = .73
X_FACTOR = 1.14
X_FACTOR_2 = 1.32
X_FACTOR_3 = 1.47


bpy.ops.wm.read_factory_settings(use_empty=True)
blender_scene = bpy.context.scene
blender_scene.render.engine = ENGINE_CYCLES
blender_scene.cycles.samples = int(os.getenv(GETENV_SPP,GETENV_8))
blender_scene.cycles.max_bounces = MAX_BOUNCES
blender_scene.cycles.use_denoising = False
blender_scene.render.resolution_x = RESOLUTION_X
blender_scene.render.resolution_y = RESOLUTION_Y
blender_scene.render.resolution_percentage=RESOLUTION_PERCENTAGE
blender_scene.render.film_transparent=True
blender_scene.render.image_settings.color_mode=COLOR_MODE_RGBA
blender_scene.world=bpy.data.worlds.new(NEW_ROOM)
blender_scene.world.color=(COLOR_X,COLOR_Y,COLOR_Z)
dst = Path(os.environ.get(GET_DEST,GET_WORK_RENDER)).absolute()
dst.mkdir(exist_ok=True,parents=True)
def mat(rgb):
    skin=bpy.data.materials.new(NEW_SKIN)
    skin.use_nodes=True
    shader=skin.node_tree.nodes.get("Principled BSDF")
    shader.inputs["Base Color"].default_value=(*rgb,1)
    shader.inputs[INPUTS_ROUGHNESS].default_value=MAT_DEFAULT_VALUE
    return skin
skin=mat((MAT_ARGUMENT_1_X,MAT_ARGUMENT_1_Y,MAT_ARGUMENT_1_Z))
nail=mat((MAT_ARGUMENT_1_X_2,MAT_ARGUMENT_1_Y_2,MAT_ARGUMENT_1_Z_2))
bpy.ops.object.camera_add(location=(0,-LOCATION_Y,LOCATION_Z))
cam=bpy.context.object
blender_scene.camera=cam
cam.data.type=TYPE_ORTHO
cam.data.ortho_scale=ORTHO_SCALE
cam.rotation_euler=(Vector((0,0,0))-cam.location).to_track_quat(TO_TRACK_QUAT_Z,TO_TRACK_QUAT_Y).to_euler()
for loc,power,hue in [((-VALUE_X_X_X,VALUE_X_X_Y,VALUE_X_X_Z),VALUE_X_Y,(1,VALUE_X_Z_Y,VALUE_X_Z_Z)),((VALUE_Y_X_X,VALUE_Y_X_Y,VALUE_Y_X_Z),VALUE_Y_Y,(VALUE_Y_Z_X,VALUE_Y_Z_Y,1)),((VALUE_Z_X_X,-VALUE_Z_X_Y,VALUE_Z_X_Z),VALUE_Z_Y,(1,VALUE_Z_Z_Y,VALUE_Z_Z_Z))]:
    bpy.ops.object.light_add(type=TYPE_AREA,location=loc)
    light_object=bpy.context.object
    light_object.data.energy=power
    light_object.data.color=hue
    light_object.data.size=SIZE
    light_object.rotation_euler=(-light_object.location).to_track_quat(TO_TRACK_QUAT_Z,TO_TRACK_QUAT_Y).to_euler()
def link(start,end,r1,r2):
    start_point,end_point=Vector(start),Vector(end)
    bpy.ops.mesh.primitive_cone_add(vertices=LINK_VERTICES,radius1=r1,radius2=r2,depth=(end_point-start_point).length,location=(start_point+end_point)/LINK_DIVISOR)
    obj=bpy.context.object
    obj.rotation_euler=(end_point-start_point).to_track_quat(TO_TRACK_QUAT_Z_2,TO_TRACK_QUAT_Y).to_euler()
def joint(position,xyz):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=JOINT_SEGMENTS, ring_count=JOINT_RING_COUNT,location=position)
    bpy.context.object.scale=xyz

for frame in range(RANGE_ARGUMENT_1):
    for side in [-1,1]:
        def point(point_x,point_y,point_z):
            return ((side*(POINT_X_OFFSET+point_x-POINT_Y_FACTOR*point_y)+POINT_Y_FACTOR_2*point_y)*POINT_FACTOR,(point_y-POINT_Y_OFFSET)*POINT_FACTOR,point_z*POINT_Z_FACTOR)
        down=[-1,0,INDEX_3,1,INDEX_5,INDEX_6][frame]
        wrist=point(POINT_ARGUMENT_1,-POINT_ARGUMENT_2,POINT_ARGUMENT_3)
        link(point(POINT_ARGUMENT_1_2,-POINT_ARGUMENT_2_2,POINT_ARGUMENT_3_2),wrist,LINK_ARGUMENT_3,LINK_ARGUMENT_4)
        joint(wrist,(JOINT_ARGUMENT_2_X,JOINT_ARGUMENT_2_Y,JOINT_ARGUMENT_2_Z))
        joint(point(0,-POINT_ARGUMENT_2_3,POINT_ARGUMENT_3_3),(JOINT_ARGUMENT_2_X_2,JOINT_ARGUMENT_2_Y_2,JOINT_ARGUMENT_2_Z_2))
        joint(point(0,POINT_ARGUMENT_2_4,POINT_ARGUMENT_3_4),(JOINT_ARGUMENT_2_X_3,JOINT_ARGUMENT_2_Y_3,JOINT_ARGUMENT_2_Z_2))
        tips=[]
        for finger_index in range(RANGE_ARGUMENT_1_2):
            finger_x=(-INDEX_X,-INDEX_Y,INDEX_Z,INDEX_W)[finger_index]
            light_object=[1,INDEX_Y_2,INDEX_Z_2,INDEX_W_2][finger_index]
            finger_reach=[INDEX_X_2,INDEX_Y_3,INDEX_Z_3,INDEX_W_3][finger_index]
            pressed=(1 if down==finger_index else 0)
            points=[point(finger_x,POINT_ARGUMENT_2_4,POINT_ARGUMENT_3_5),point(finger_x*X_FACTOR,L_FACTOR*light_object+F_FACTOR*pressed,OFFSET-F_FACTOR_2*pressed),point(finger_x*X_FACTOR_2,L_FACTOR_2*light_object+F_FACTOR_3*pressed,OFFSET_2-F_FACTOR_4*pressed),point(finger_x*X_FACTOR_3,L_FACTOR_3*light_object+F_FACTOR_5*pressed,OFFSET_3-F_FACTOR_6*pressed)]
            for joint_index,joint_point in enumerate(points):
                radius=finger_reach*(1-J_FACTOR*joint_index)
                joint(joint_point,(radius,radius,radius))
                if joint_index:link(points[joint_index-1],joint_point,radius+RADIUS_OFFSET,radius)
            tips.append(points[-1])
        pressed=down==DOWN_LIMIT
        thumb=[point(-POINT_ARGUMENT_1_3,-POINT_ARGUMENT_2_5,POINT_ARGUMENT_3_6),point(-POINT_ARGUMENT_1_4,-POINT_ARGUMENT_2_6,POINT_ARGUMENT_3_7),point(-POINT_ARGUMENT_1_5,POINT_ARGUMENT_2_7,OFFSET_4-F_FACTOR_7*pressed),point(-POINT_ARGUMENT_1_6,POINT_ARGUMENT_2_8,OFFSET_5-F_FACTOR_8*pressed)]
        for joint_index,joint_point in enumerate(thumb):
            radius=OFFSET_6-joint_index*J_FACTOR_2
            joint(joint_point,(radius,radius,radius))
            if joint_index:link(thumb[joint_index-1],joint_point,radius+RADIUS_OFFSET_2,radius)
        bpy.ops.object.select_all(action=ACTION_DESELECT)
        for obj in blender_scene.objects:
            if obj.type==TYPE_MESH and not obj.data.materials:obj.select_set(True)
        bpy.ops.object.join()
        hand=bpy.context.object
        bpy.ops.object.transform_apply(location=True,rotation=True,scale=True)
        hand.data.remesh_voxel_size=REMESH_VOXEL_SIZE
        bpy.ops.object.voxel_remesh()
        mod=hand.modifiers.new(NEW_SOFTEN,NEW_SMOOTH)
        mod.factor=FACTOR
        mod.iterations=ITERATIONS
        hand.data.materials.append(skin)
        bpy.ops.object.shade_smooth()
    blender_scene.render.filepath=str(dst/("typing%d.png"%frame))
    bpy.ops.render.render(write_still=True)
    for leftover in list(blender_scene.objects):
        if leftover.type==TYPE_MESH:bpy.data.objects.remove(leftover,do_unlink=True)
