import socket,json,sys,time
def conn(path):
    s=socket.socket(socket.AF_UNIX);s.connect(path);f=s.makefile('rw')
    f.readline();cmd(f,'qmp_capabilities');return f
def cmd(f,name,**args):
    f.write(json.dumps({'execute':name,'arguments':args})+'\n');f.flush()
    while True:
        r=json.loads(f.readline())
        if 'return' in r or 'error' in r: return r
KEYS={' ':'spc',',':'comma','\n':'ret','\t':'tab','.':'dot','-':'minus','\\':'backslash',':':'shift-semicolon','/':'slash','_':'shift-minus'}
def key(f,k): return cmd(f,'human-monitor-command',**{'command-line':'sendkey '+k})
def typ(f,text):
    for ch in text:
        k=KEYS.get(ch)
        if k is None: k=('shift-'+ch.lower()) if ch.isupper() else ch
        key(f,k);time.sleep(0.08)
if __name__=='__main__':
    f=conn(sys.argv[1]);op=sys.argv[2]
    if op=='shot': print(cmd(f,'screendump',filename=sys.argv[3],format='png'))
    elif op=='keys':
        for k in sys.argv[3:]: key(f,k);time.sleep(0.25)
    elif op=='type': typ(f,sys.argv[3])
    elif op=='quit': cmd(f,'quit')
