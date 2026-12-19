# addfloppy.py IMG NAME FILE: add FILE to a FAT12 floppy image as 8.3 NAME (no extension).
import sys,struct
img=bytearray(open(sys.argv[1],'rb').read()); name=sys.argv[2].upper().ljust(11)[:11].encode(); data=open(sys.argv[3],'rb').read()
bps,spc,res,nfat,rootn,_,_,spf=struct.unpack_from('<HBHBHHBH',img,11)
fat=res*bps; root=fat+nfat*spf*bps; dstart=root+rootn*32
def get(n):
    v=struct.unpack_from('<H',img,fat+n*3//2)[0]; return v>>4 if n&1 else v&0xfff
def setf(n,val):
    for k in range(nfat):
        o=fat+k*spf*bps+n*3//2; v=struct.unpack_from('<H',img,o)[0]
        v=(v&0x000f)|(val<<4) if n&1 else (v&0xf000)|val
        struct.pack_into('<H',img,o,v)
csize=spc*bps; need=-(-len(data)//csize)
free=[n for n in range(2,(len(img)-dstart)//csize+2) if get(n)==0][:need]
for i,n in enumerate(free):
    setf(n, free[i+1] if i+1<len(free) else 0xfff)
    o=dstart+(n-2)*csize; img[o:o+csize]=data[i*csize:(i+1)*csize].ljust(csize,b'\0')
for e in range(rootn):
    o=root+e*32
    if img[o] in (0,0xe5):
        img[o:o+32]=bytes(32); img[o:o+11]=name; img[o+11]=0x20
        struct.pack_into('<HH',img,o+22,0,0x5592)  # 2022-12-18-ish date
        struct.pack_into('<H',img,o+26,free[0]); struct.pack_into('<I',img,o+28,len(data)); break
open(sys.argv[1],'wb').write(img)
