static int dispatch(int index, unsigned char *in, int n, unsigned char *out, int cap) {
    const zend_module_entry *module=gphp_module();
    if (module->abi!=3 || module->mshutdown || module->rinit ||
        module->rshutdown || module->info || n<0 || cap<1) return -1;
    if (!gphp_registration.initialized) {
        gphp_registration.initialized=1;
        if (module->minit && module->minit(0)!=SUCCESS) gphp_registration.failed=1;
    }
    if (gphp_registration.failed) return -1;
    int used=0;
    if (index<0) {
        used=snprintf((char *)out,cap,"!%s|%s|%s",module->name,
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
                uint32_t refs=0;
                if (f->refs) {
                    for (unsigned j=0; f->refs[j]!=255; ++j) {
                        if (j>=32) return -1;
                        if (f->refs[j]) refs|=1u<<j;
                    }
                }
                char suffix[10]="";
                if(refs) snprintf(suffix,sizeof suffix,"~%x",refs);
                int len=snprintf((char *)out+used,cap-used,"%s%s%s%s",
                                 ce ? ce->name : "",ce ? "::" : "",f->name,suffix);
                if (len<=0 || len>=cap-used) return -1;
                used+=len+1;
            } else if (index==0) { selected=f; break; }
            else index--;
        }
        if (selected) break;
    }
    if (index<0) return used;
    if (!selected || !selected->handler) return -1;
    /* The Go adapter supplies the guest frame as out, and the current
     * linear memory as in. Check offsets before forming any C pointer. */
    uint32_t frame[7];
    if (cap!=sizeof frame || !in || !out || gphp_current) return -1;
    memcpy(frame,out,sizeof frame);
    if (frame[2]>32 || frame[6]!=65536) return -1;
    gphp_call c={.result=-1,.memory=in,.size=n,.argc=(int)frame[2],.capacity=frame[6]};
    gphp_current=&c;
    c.args=gphp_at(frame[3],c.argc*sizeof(zval),8);
    c.retval=gphp_at(frame[4],sizeof(zval),8);
    c.out=gphp_at(frame[5],c.capacity,1);
    if (c.args && c.retval && c.out) selected->handler(&c);
    gphp_current=NULL;
    return c.result;
}
__attribute__((visibility("default")))
int GPHP_ENTRY(int i,unsigned char *in,int n,unsigned char *out,int cap){
    return dispatch(i,in,n,out,cap);
}
