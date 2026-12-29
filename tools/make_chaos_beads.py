"""Bake original ragged charge masks and a looping flame strip (Pillow, dev only)."""
from math import atan2, cos, hypot, pi, sin
from pathlib import Path
from PIL import Image, ImageDraw, ImageFilter

W, H, N = 64, 80, 12
CX, CY, R = 32, 52, 19
atlas = Image.new('RGBA', (W*N, H*2))
for fire in range(2):
    for frame in range(N):
        phase = frame*2*pi/N
        fill = 1 if fire else frame/(N-1)
        tile = Image.new('RGBA', (W, H))
        if fire:
            draw = ImageDraw.Draw(tile)
            for i in range(7):
                x = CX + (i-3)*4.8
                y = 42 + abs(i-3)*1.8
                sway = sin(phase+i*1.7)*4
                length = 12 + (3-abs(i-3))*3 + 8*sin(phase+i*2.1)
                for k,col in [(1,(254,70,10,215)),(.63,(255,177,27,240))]:
                    draw.polygon([(x-7*k,y+8),(x-3*k+sway,y-length*.42*k),
                                  (x+sway*1.5,y-length*k),(x+4*k+sway,y-length*.3*k),
                                  (x+7*k,y+7)], fill=col)
            tile = Image.alpha_composite(tile.filter(ImageFilter.GaussianBlur(2.5)), tile)
        pixels=tile.load()
        for y in range(29, H):
            for x in range(7, W-7):
                dx,dy=x-CX,y-CY
                r,a=hypot(dx,dy),atan2(dy,dx)
                tear=1.3*sin(13*a)+.9*sin(23*a+.8)+.6*sin(47*a)
                if r>R+2+tear: continue
                grain=sin(dx*.66+dy*.28)*sin(dy*.52)*5
                # The rising edge splits into diagonal, uneven streaks.
                front=(1-2*fill)*(R+6)+2*sin(dx*.53)+1.5*sin(dx*1.38)
                lit=fill>0 and dy>=front
                if r>R-.5+tear*.6: col=(58,27,18,238) if lit else (29,26,33,239)
                elif r>R-3+tear*.36: col=(255,201,106,255) if lit else (83,72,70,240)
                elif lit:
                    heat=int(18*(1-r/R)+grain); col=(218+heat,57+heat,20,255)
                    if dy-front<2 and fill<1: col=(255,205,87,255)
                else: col=(int(29+grain),int(24+grain),int(28+grain),243)
                pixels[x,y]=col
        atlas.paste(tile,(frame*W,fire*H))
atlas.save(Path(__file__).resolve().parents[1]/'cmd/rakion/hud_art/chaos_beads.png')
