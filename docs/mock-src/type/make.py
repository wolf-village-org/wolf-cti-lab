# /// script
# requires-python = ">=3.11"
# dependencies = ["fonttools==4.69.1", "brotli==1.2.1", "shapely==2.2.0"]
# ///
"""Build the WOLF Brush display family. Run with uv run make.py.
The centre lines are hand specified in 200-unit coordinates, y increasing downward.
Triples are x,y,brush radius. No logo/image or other font is used as an input.
"""
import math, random, string
from pathlib import Path
from shapely.geometry import Polygon, Point
from shapely.geometry.polygon import orient
from shapely import union_all, set_precision
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from fontTools.agl import UV2AGL

# Stroke order, pressure and taper direction are particular to each letter.
# / means a long, dry exit, ^ means a dry attack. Dots are placed separately.
design = {
'C':(103,[
 '90,40,2 83,23,10 69,15,13 47,23,13 24,55,13 14,94,12 20,118,13 40,125,12 65,111,11 89,82,1/',
 '^84,25,1 79,34,6 71,43,1']),
'T':(99,[
 '57,14,5 51,32,13 43,70,13 37,108,12 37,145,1/',
 '^3,35,3 20,28,13 51,21,13 81,16,10 108,11,1/']),
'I':(42,['^32,1,1 26,24,13 19,65,13 13,105,12 10,140,1/']),
'L':(90,['^34,-2,1 28,23,12 22,62,13 15,111,12 15,137,3/',
 '^0,129,1 18,118,13 45,110,12 62,105,10 82,96,1/']),
'A':(109,['^0,148,1 18,107,12 48,48,12 71,12,11 75,6,5',
 '72,7,6 73,23,13 78,68,12 85,111,11 95,145,1/',
 '^0,104,2 20,95,11 53,88,11 80,82,9 107,73,1/']),
'B':(105,[
 '^37,4,1 29,31,12 21,74,12 15,112,11 13,139,2/',
 '^8,42,2 30,24,12 62,13,12 83,20,11 80,40,11 60,59,10 32,74,9',
 '26,75,7 53,66,12 81,71,12 86,87,12 70,106,13 40,121,13 16,126,12 1,130,1/']),
'D':(107,['^34,6,2 28,35,13 18,86,13 11,137,3/',
 '^8,34,1 30,19,11 58,17,12 83,32,12 92,62,14 79,94,13 48,116,13 21,126,11 0,132,1/']),
'E':(90,['^34,3,2 28,23,13 20,65,12 14,110,12 13,138,2/',
 '^7,32,2 34,23,13 70,15,11 102,12,1/',
 '^8,84,2 28,74,11 60,66,9 86,59,1/',
 '^0,133,1 16,123,12 47,115,12 91,102,1/']),
'F':(88,['^36,1,1 27,27,13 19,69,12 15,112,12 15,151,1/',
 '^3,34,1 26,26,12 64,16,12 101,11,1/',
 '^0,89,2 22,79,11 53,70,11 88,61,1/']),
'G':(111,[
 '90,34,2 81,18,12 61,17,13 34,38,12 16,77,13 16,110,12 34,121,12 57,109,10 82,78,8',
 '^47,84,2 65,76,10 86,69,11 114,63,1/',
 '88,65,4 82,87,12 77,117,11 74,147,1/']),
'H':(113,['^34,-1,2 28,26,13 19,73,12 10,140,2/',
 '^106,0,1 97,24,12 87,74,13 80,133,3/',
 '^0,89,2 24,78,11 60,69,11 109,56,1/']),
'J':(88,['^78,1,1 69,23,13 60,70,13 50,110,12 34,126,13 15,114,10 3,88,1/',
 '^28,33,1 57,22,11 96,13,2/']),
'K':(107,['^34,0,1 28,26,13 18,76,13 10,140,1/',
 '^12,94,1 38,65,12 79,26,12 111,3,2/',
 '34,65,6 45,79,13 63,101,12 98,137,1/']),
'M':(137,['^4,139,1 13,94,11 31,32,13 41,7,6',
 '40,8,7 43,35,14 50,79,12 57,114,6',
 '56,114,6 71,86,12 105,28,12 120,7,5',
 '119,6,6 116,39,13 111,92,12 113,139,1/']),
'N':(115,['^8,139,1 16,89,12 31,23,12 36,7,7',
 '36,8,6 45,38,12 67,90,13 80,127,7',
 '80,127,5 86,91,12 101,22,13 110,-6,2/']),
'O':(110,[
 '^69,6,2 47,21,12 23,56,13 13,93,13 19,119,12 40,126,13 68,102,13 84,65,12 86,32,12 71,18,12 48,22,9 22,42,1/',
 '^85,46,1 88,64,6 77,98,5 48,137,1/']),
'P':(98,['^34,8,2 26,36,13 17,84,13 12,143,1/',
 '^6,48,1 26,28,11 61,14,12 82,20,12 84,39,12 65,61,13 35,76,10 7,82,2/']),
'Q':(110,['^64,6,1 42,22,12 21,55,13 13,89,12 21,115,12 44,121,13 70,98,13 87,54,12 80,24,13 59,18,12 23,41,1/',
 '^40,76,1 57,93,10 74,116,11 106,149,1/']),
'R':(106,['^35,2,1 27,29,12 17,82,13 12,139,1/',
 '^4,43,1 30,23,12 62,14,12 84,24,12 78,45,12 52,64,12 21,75,8',
 '25,76,7 46,87,12 67,105,12 98,136,1/']),
'S':(97,['^89,37,1 86,20,11 68,15,13 37,28,12 17,53,13 37,67,12 71,76,13 78,92,12 57,114,12 26,125,13 11,117,10 4,101,1/']),
'U':(110,['^36,1,2 25,26,13 14,80,13 17,114,12 36,124,13 60,106,12 78,70,12 97,8,3/',
 '^103,3,1 92,44,9 79,102,10 79,134,1/']),
'V':(107,['^6,4,2 16,27,13 25,76,13 35,122,10 39,130,4',
 '37,127,5 58,83,11 86,33,12 115,-5,1/']),
'W':(164,['^14,-39,1 9,-10,8 11,17,14 22,65,15 33,108,12 39,138,2/',
 '33,122,6 47,93,11 69,45,12 80,18,5',
 '80,18,6 87,51,12 99,91,14 108,129,7',
 '105,133,3 118,96,14 143,40,14 157,-9,9 154,-42,1/']),
'X':(110,['^16,0,2 31,26,12 58,76,13 93,139,1/',
 '^2,139,1 21,109,11 68,51,12 108,4,1/']),
'Y':(105,['^14,0,1 24,25,13 45,75,10','^110,-4,1 86,28,12 47,72,12 26,144,2/']),
'Z':(98,['^3,32,1 27,23,13 89,13,10 94,14,5',
 '94,13,5 64,52,11 29,97,12 7,128,7',
 '^2,128,2 19,122,12 52,115,12 96,103,1/']),
'0':(102,['^64,5,1 38,22,12 14,75,13 17,116,12 35,124,12 64,94,12 81,43,12 70,17,12 44,20,8 24,46,1/','^14,119,1 43,71,5 80,21,1/']),
'1':(65,['^2,51,1 28,29,11 50,12,6','48,13,6 41,40,13 30,89,13 24,140,1/']),
'2':(95,['^13,57,1 24,33,12 55,16,12 80,26,12 70,56,12 38,91,11 6,127,7','^5,130,2 25,122,12 61,113,12 94,105,1/']),
'3':(95,['^9,47,1 25,29,11 56,15,12 78,23,12 67,49,11 36,68,9','32,70,6 68,66,11 77,86,13 57,111,12 23,125,12 1,107,1/']),
'4':(104,['^53,2,2 32,35,12 7,87,9 39,82,11 100,67,1/', '^86,1,1 76,36,12 63,86,13 57,139,1/']),
'5':(92,['^17,31,2 43,22,12 95,11,1/','32,17,5 25,39,12 15,74,7 47,60,12 73,70,12 73,97,12 40,122,13 19,120,10 1,103,2/']),
'6':(94,['^83,13,1 64,16,11 30,48,13 13,91,13 22,118,12 42,122,12 68,102,12 76,76,12 54,64,12 26,76,9 10,98,1/']),
'7':(90,['^2,33,1 34,22,13 88,13,7 64,49,12 40,91,12 21,140,1/']),
'8':(92,['^67,11,2 40,18,11 21,43,11 44,67,12 71,89,12 60,113,11 27,124,12 12,107,12 21,84,11 62,56,11 78,30,11 63,15,11 33,24,1/']),
'9':(94,['^80,12,1 55,16,12 24,35,11 16,62,12 37,76,12 60,63,12 78,20,7 69,66,12 48,109,13 14,135,2/']),
'-':(74,['^5,84,1 24,75,11 69,64,1/']),
'_':(100,['^3,145,1 31,140,10 97,132,1/']),
'/':(79,['^1,146,2 20,99,10 49,43,11 80,-5,1/']),
'+':(94,['^2,85,1 46,73,10 95,60,1/','^62,21,2 48,67,11 35,125,1/']),
'.':(40,['12,128,10 16,118,10']),
',':(41,['21,113,10 18,129,11 1,157,1/']),
':':(44,['24,54,10 29,44,10','12,124,10 16,114,10']),
'!':(45,['^37,0,2 25,35,13 13,94,1/','11,127,10 15,116,10']),
'?':(83,['^8,44,1 28,23,11 58,15,12 69,38,11 38,70,11 27,96,1/','20,127,10 25,116,10'])
}
def point(samples,t):
    j=min(int(t),len(samples)-2)
    a,b,c,d=[samples[max(0,min(len(samples)-1,j+i))] for i in (-1,0,1,2)]
    u=t-j
    return tuple(v+.5*u*(w-x+u*(2*x-5*v+4*w-y+u*(-x+3*v-3*w+y))) for x,v,w,y in zip(a,b,c,d))

def stroke(spec,rng):
    ctl=[tuple(map(float,p.split(','))) for p in spec.strip('^/').split()]
    n=sum(max(3,int(math.dist(a[:2],b[:2])/2)) for a,b in zip(ctl,ctl[1:]))
    pts=[point(ctl,(len(ctl)-1)*j/n) for j in range(n+1)]
    def basis(i):
        x,y,r=pts[i]
        a,b=pts[max(0,i-1)],pts[min(n,i+1)]
        theta=math.atan2(b[1]-a[1],b[0]-a[0])
        tangent=complex(math.cos(theta),math.sin(theta))
        return complex(x,y),tangent,r*.91
    def xy(z):
        return (z.real,z.imag)
    def side(i,s):
        z,u,r=basis(i)
        return z+1j*u*s*(max(.3,r+rng.uniform(-.9,.9)))
    # Edge fibres lengthen around the entry and exit of each brush stroke.
    faces=[Polygon([xy(side(i,1)) for i in range(n+1)]+[xy(side(i,-1)) for i in range(n,-1,-1)]).buffer(0)]
    cut=[]
    for i,dry in [(0,spec.startswith('^')),(n,spec.endswith('/'))]:
        z,u,r=basis(i)
        dr=u if i==0 else -u
        if dry:
            for _ in range(12):
                j=min(n-1,rng.randint(7,23))
                c,v,w=basis(j if i==0 else n-j)
                f=rng.uniform(-.95,.95)
                tip=z+dr*rng.uniform(-2,19)+u*1j*f*rng.uniform(4,14)
                top=c+v*1j*f*w
                faces.append(Polygon([xy(top+v*1j*2.1),xy(tip),xy(top-v*1j*2.1)]))
            for _ in range(6):
                h=rng.uniform(-.9,.9)
                p=z+u*1j*h*10-dr*5
                cut.append(Polygon([xy(p),xy(p+1j*u*rng.uniform(.6,1.9)),xy(p+dr*rng.uniform(14,34)-u*1j*h*1.3)]))
        else:
            faces.append(Point(xy(z)).buffer(r,quad_segs=5))
    # Ink gathers on the outside of bends, with fine dry trails left at the edges.
    for _ in range(n//2):
        i=rng.randrange(0,n+1)
        z,v,r=basis(i)
        s=rng.choice([-1,1])
        h=1j*v*s
        z+=h*r
        a=rng.uniform(-1,1)
        l=rng.uniform(3,21)
        faces.append(Polygon([xy(z-h*3),xy(z+h*rng.uniform(1,3.6)+v*a*l),xy(z+v*4-h*.6)]))
        if rng.random()<.44:
            dot=z+h*rng.uniform(1,9)
            faces.append(Point(xy(dot)).buffer(rng.uniform(.35,1.15),quad_segs=2))
        if rng.random()<.24:
            pos=z-h*rng.uniform(1.5,5)
            cut.append(Polygon([xy(pos),xy(pos+v*4-h*rng.uniform(.4,1.15)),xy(pos+v*13)]))
    return union_all(faces).difference(union_all(cut))

def outline(ch):
    rng=random.Random('wolf-brush-v1/'+ch)
    geom=union_all([stroke(p,rng) for p in design[ch][1]])
    return set_precision(geom.simplify(.38),.2)

def to_glyph(geometry):
    pen=TTGlyphPen(None)
    for poly in getattr(geometry,'geoms',[geometry]):
        if poly.area<.5:continue
        poly=orient(poly,sign=1)
        for path in [poly.exterior,*poly.interiors]:
            if Polygon(path).area<.55:continue
            pts=[(round(x*5),round((136-y)*5)) for x,y in path.coords[:-1]]
            pen.moveTo(pts[0])
            for p in pts[1:]:pen.lineTo(p)
            pen.closePath()
    return pen.glyph()

def build():
    dest=Path(__file__).parent
    fb=FontBuilder(1000,isTTF=True)
    glyphs={'.notdef':to_glyph(Polygon([(10,10),(100,10),(100,136),(10,136)],holes=[[(20,20),(90,20),(90,126),(20,126)]])),
            'space':TTGlyphPen(None).glyph()}
    cmap={32:'space',160:'space'}
    metrics={'.notdef':(550,50),'space':(126,0)}
    for c,(width,_) in design.items():
        name=UV2AGL[ord(c)]
        shape=outline(c)
        glyphs[name]=to_glyph(shape)
        metrics[name]=((width+6)*5,round(shape.bounds[0]*5))
        cmap[ord(c)]=name
        if c in string.ascii_uppercase:cmap[ord(c.lower())]=name
    fb.setupGlyphOrder(list(glyphs))
    fb.setupCharacterMap(cmap)
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics(metrics)
    fb.setupHorizontalHeader(ascent=920,descent=-180,lineGap=0)
    fb.setupNameTable(dict(familyName="WOLF Brush",styleName="Regular",uniqueFontIdentifier="WOLF-Brush-Regular-1.000",
        fullName="WOLF Brush Regular",psName="WOLFBrush-Regular",version="Version 1.000",
        description="Uppercase brush lettering for WOLF CTI Lab"))
    fb.setupOS2(sTypoAscender=920,sTypoDescender=-180,sTypoLineGap=0,
        usWinAscent=940,usWinDescent=180,sCapHeight=680,sxHeight=680,usWeightClass=400,fsType=0)
    fb.setupPost()
    fb.setupMaxp()
    fb.font['head'].created=fb.font['head'].modified=3900000000
    fb.font.recalcTimestamp=False
    for fl,suffix in [(None,'ttf'),('woff2','woff2')]:
        fb.font.flavor=fl
        filename=dest/('WOLF-Brush.'+suffix)
        fb.save(filename)
        f=TTFont(filename,checkChecksums=2)
        assert f.getBestCmap()==cmap
        for g in f.getGlyphOrder():
            f['glyf'][g].getCoordinates(f['glyf'])
        print(filename.name,len(glyphs),filename.stat().st_size)
if __name__=='__main__':build()
