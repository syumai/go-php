/* Included after the extension. Negative indices enumerate the entry table.
 * Arguments are length-prefixed, NUL-terminated byte strings. */
static int dispatch(int index, unsigned char *in, int n, unsigned char *out, int cap) {
    const zend_module_entry *module=gphp_module();
    if (module->abi!=2 || module->mshutdown || module->rinit ||
        module->rshutdown || module->info || n<0 || cap<1) return -1;
    if (!gphp_registration.initialized) {
        gphp_registration.initialized=1;
        if (module->minit && module->minit(0)!=SUCCESS) gphp_registration.failed=1;
    }
    if (gphp_registration.failed) return -1;
    int used=0;
    if (index<0) {
        used=snprintf((char *)out,cap,"@%s|%s|%s",module->name,
                      module->version ? module->version : "0",gphp_registration.constants);
        if (used<0 || used>=cap) return -1;
        used++;
    }
    const zend_function_entry *selected=NULL;
    for (size_t i=0; i<=gphp_registration.count; i++) {
        const zend_class_entry *ce=i ? &gphp_registration.classes[i-1] : NULL;
        const zend_function_entry *f=ce ? ce->methods : module->functions;
        if (!f) continue;
        for (;f->name;f++) {
            if (!f->handler) return -1;
            if (index<0) {
                int len=snprintf((char *)out+used,cap-used,"%s%s%s",
                                 ce ? ce->name : "",ce ? "::" : "",f->name);
                if (len<=0 || len>=cap-used) return -1;
                used+=len+1;
            } else if (index==0) { selected=f; break; }
            else index--;
        }
        if (selected) break;
    }
    if (index<0) return used;
    if (!selected || !selected->handler) return -1;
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
    selected->handler(&c);
    return c.result;
}
__attribute__((visibility("default")))
int GPHP_ENTRY(int i,unsigned char *in,int n,unsigned char *out,int cap){
    return dispatch(i,in,n,out,cap);
}
