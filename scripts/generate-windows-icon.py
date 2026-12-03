#!/usr/bin/env python3
"""Regenerate the checked-in amd64 COFF resource from the project's ICO.
Requires clang only when regenerating, not during normal Nyra builds.
RT_GROUP_ICON ID 3 is used by Wails' native Windows window.
"""
import pathlib, struct, subprocess, tempfile
root=pathlib.Path(__file__).resolve().parents[1]
raw=(root/'desktop/assets/nyra.ico').read_bytes()
zero,kind,count=struct.unpack_from('<HHH',raw)
assert zero==0 and kind==1 and 0<count<32
images=[]; group=bytearray(struct.pack('<HHH',0,1,count))
for i in range(count):
    w,h,c,r,planes,bits,size,offset=struct.unpack_from('<BBBBHHII',raw,6+i*16)
    assert offset+size<=len(raw)
    images.append(raw[offset:offset+size])
    group.extend(struct.pack('<BBBBHHIH',w,h,c,r,planes,bits,size,i+1))
lines=['.section .rsrc,"dr"','.p2align 2','base:']
def directory(name,items):
    lines.extend([f'{name}:','.long 0,0','.short 0,0,0,'+str(len(items))])
    for id_,label,sub in items:lines.extend([f'.long {id_}',f'.long {label}-base'+('+0x80000000' if sub else '')])
directory('root',[(3,'icons',True),(14,'groups',True)])
directory('icons',[(i+1,f'lang{i}',True) for i in range(count)])
directory('groups',[(3,'lang_group',True)])
for i in range(count):directory(f'lang{i}',[(1033,f'entry{i}',False)])
directory('lang_group',[(1033,'entry_group',False)])
for label,data in [(str(i),v) for i,v in enumerate(images)]+[('_group',group)]:
    lines.extend([f'entry{label}:',f'.rva payload{label}',f'.long {len(data)},0,0'])
for label,data in [(str(i),v) for i,v in enumerate(images)]+[('_group',group)]:
    lines.extend(['.p2align 2',f'payload{label}:'])
    for i in range(0,len(data),32):lines.append('.byte '+','.join(map(str,data[i:i+32])))
with tempfile.TemporaryDirectory() as d:
    source=pathlib.Path(d)/'icon.s';source.write_text('\n'.join(lines)+'\n')
    subprocess.run(['clang','-target','x86_64-pc-windows-msvc','-c',str(source),'-o',str(root/'desktop/icon_windows_amd64.syso')],check=True)
# Go's internal PE linker applies section-relative relocation addends rather
# than the named local symbol offset. Normalize clang's COFF relocations to
# the section symbol + explicit payload offset (the standard resource form).
p=root/'desktop/icon_windows_amd64.syso'
b=bytearray(p.read_bytes())
_,sections,_,symptr,nsyms,optional,_=struct.unpack_from('<HHIIIHH',b)
for i in range(sections):
    start=20+optional+40*i
    if b[start:start+8].rstrip(b'\0')!=b'.rsrc':continue
    _,_,size,data,reloc,_,nreloc,_,_=struct.unpack_from('<IIIIIIHHI',b,start+8)
    secindex=next(j for j in range(nsyms) if b[symptr+j*18:symptr+j*18+8].rstrip(b'\0')==b'.rsrc' and struct.unpack_from('<h',b,symptr+j*18+12)[0]==i+1)
    for j in range(nreloc):
        at=reloc+10*j
        offset,symbol,kind=struct.unpack_from('<IIH',b,at)
        assert kind==3 and offset+4<=size
        addend=struct.unpack_from('<I',b,symptr+symbol*18+8)[0]
        struct.pack_into('<I',b,data+offset,addend+struct.unpack_from('<I',b,data+offset)[0])
        struct.pack_into('<I',b,at+4,secindex)
    break
else:raise RuntimeError('resource section missing')
p.write_bytes(b)
