/* Included after the extension. Negative indices enumerate the entry table.
 * Arguments are length-prefixed, NUL-terminated byte strings. */
static int dispatch(int index, unsigned char *in, int n, unsigned char *out, int cap) {
    const zend_module_entry *module=gphp_module();
    if (module->abi!=1 || module->minit || module->mshutdown || module->rinit ||
        module->rshutdown || module->info || !module->functions || n<0 || cap<1) return -1;
    const zend_function_entry *f=module->functions;
    if(index<0) {
        int used=0;
        for(;f->name;f++) {
            size_t len=strlen(f->name);
            if(len==0 || len>=(size_t)(cap-used)) return -1;
            memcpy(out+used,f->name,len+1);
            used+=(int)len+1;
        }
        return used;
    }
    for(;index>0 && f->name;index--) f++;
    if(!f->name || !f->handler) return -1;
    gphp_call c={.result=-1,.out=out,.capacity=cap};
    while(n) {
        if(n<5 || c.argc==32) return -1;
        uint32_t len;
        memcpy(&len,in,4);
        if(len>(uint32_t)(n-5) || in[4+len]) return -1;
        c.argv[c.argc]=(char *)in+4;
        c.lengths[c.argc++]=len;
        in+=5+len;
        n-=5+len;
    }
    f->handler(&c);
    return c.result;
}
#ifdef __wasm__
static unsigned char input[65536],output[65536];
unsigned char *ginput(void){return input;}
unsigned char *goutput(void){return output;}
int ginvoke(int i,int n){return n>65536?-1:dispatch(i,input,n,output,sizeof output);}
#else
__attribute__((visibility("default")))
int GPHP_ENTRY(int i,unsigned char *in,int n,unsigned char *out,int cap){
    return dispatch(i,in,n,out,cap);
}
#endif
