from PIL import Image, ImageDraw
import pathlib
root=pathlib.Path(__file__).parent
(root/"app/ui/images").mkdir(parents=True, exist_ok=True)
for size,name in [(64,"icon_64.png"),(256,"icon_256.png")]:
    img=Image.new("RGBA",(size,size),(0,0,0,0)); d=ImageDraw.Draw(img)
    d.rounded_rectangle([0,0,size,size],radius=size//5,fill=(22,104,220,255))
    # cloud + down arrow
    d.ellipse([size*.18,size*.22,size*.55,size*.55],fill=(255,255,255,255))
    d.ellipse([size*.42,size*.18,size*.82,size*.55],fill=(255,255,255,255))
    d.rectangle([size*.18,size*.38,size*.82,size*.55],fill=(255,255,255,255))
    cx=size//2
    d.rectangle([cx-size//14,size*.48,cx+size//14,size*.72],fill=(255,140,0,255))
    d.polygon([(cx-size//6,size*.68),(cx+size//6,size*.68),(cx,size*.88)],fill=(255,140,0,255))
    img.save(root/"app/ui/images"/name)
    if size==64: img.save(root/"ICON.PNG")
    else: img.save(root/"ICON_256.PNG")
print("icon ok")
