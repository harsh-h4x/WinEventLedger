"""Render a terminal-style PNG from the real synthetic CLI output."""
from pathlib import Path
import subprocess
from PIL import Image, ImageDraw, ImageFont

args=["./wineventledger","examples/synthetic-export.xml"]
run=subprocess.run(args,capture_output=True,text=True,check=True)
if run.stderr:
    raise SystemExit("unexpected stderr")
lines=["$ wineventledger examples/synthetic-export.xml"]+run.stdout.rstrip().splitlines()
Path("docs/demo-output.txt").write_text("\n".join(lines)+f"\nexit status: {run.returncode}\n")
img=Image.new("RGB",(1100,355),"#17152e")
d=ImageDraw.Draw(img)
d.rounded_rectangle((7,7,1093,348),radius=16,outline="#8060a1",width=2)
d.rectangle((9,9,1091,45),fill="#25213b")
for i,c in enumerate(("#db7479","#f5bf6b","#bd99e9")):
    p=24+i*22
    d.ellipse((p,20,p+11,31),fill=c)
font=ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",19)
heading=ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",16)
d.text((100,18),"WinEventLedger 0.1.0 | actual CLI output | synthetic fixture",font=heading,fill="#e7def4")
y=59
for i,line in enumerate(lines):
    d.text((24,y),line,font=font,fill="#f5bf6b" if i==0 else "#e8e4f4")
    y+=25
d.text((24,320),f"exit status: {run.returncode} | payload and user identifiers not emitted",font=heading,fill="#bd99e9")
img.quantize(colors=16).save("assets/demo.png",optimize=True)
