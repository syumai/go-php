#ifndef GPHP_PHP_H
#define GPHP_PHP_H
/* gphp extension SDK v2. Only values cross the boundary, never Zend pointers. */
#include <stdint.h>
#include <inttypes.h>
#include <stdbool.h>
#include <stdarg.h>
#define ZEND_LONG_FMT "%" PRId64
#include <stdlib.h>
#include <stdio.h>
#include <string.h>
#include <errno.h>
typedef int64_t zend_long;
typedef struct {
    int argc, next, result;
    char *argv[32];
    size_t lengths[32];
    unsigned char *out;
    int capacity;
} gphp_call;
typedef struct { const char *name; void (*handler)(gphp_call *); } zend_function_entry;
typedef struct {
    int abi;
    const char *name;
    const zend_function_entry *functions;
    int (*minit)(int);
    void *mshutdown, *rinit, *rshutdown, *info;
    const char *version;
    int flags;
} zend_module_entry;
#define STANDARD_MODULE_HEADER 2
#define STANDARD_MODULE_PROPERTIES 0
#define SUCCESS 0
#define FAILURE -1
#define PHP_MINIT(name) gphp_start_##name
#define PHP_MINIT_FUNCTION(name) int PHP_MINIT(name)(int module_number)
#define CONST_CS 0
#define CONST_PERSISTENT 1
#define CONST_DEPRECATED 2
#define REGISTER_LONG_CONSTANT(name,value,flags) gphp_constant(name,value)

typedef struct { const char *name; const zend_function_entry *methods; } zend_class_entry;
#define INIT_CLASS_ENTRY(ce,n,fns) do { (ce)=(zend_class_entry){n,fns}; } while(0)
#define ZEND_ACC_PUBLIC 1
#define ZEND_ACC_STATIC 16
#define PHP_METHOD(cls,name) void zim_##cls##_##name(gphp_call *call)
#define PHP_ME(cls,name,arginfo,flags) {#name,((flags)&ZEND_ACC_STATIC) ? zim_##cls##_##name : NULL},
#define ZEND_METHOD PHP_METHOD
#define ZEND_ME PHP_ME

/* Adapter calls are serialized. Only immutable module metadata is shared. */
static struct {
    int initialized, failed;
    size_t count, used;
    zend_class_entry classes[64];
    char constants[8192];
} gphp_registration;

static inline zend_class_entry *zend_register_internal_class(const zend_class_entry *ce) {
    if (!ce || !ce->name || !ce->methods || gphp_registration.count >= 64) {
        gphp_registration.failed=1;
        return NULL;
    }
    zend_class_entry *dst=&gphp_registration.classes[gphp_registration.count++];
    *dst=*ce;
    return dst;
}
static inline void gphp_constant(const char *name, zend_long value) {
    size_t n=gphp_registration.used, left=sizeof(gphp_registration.constants)-n;
    int wrote=snprintf(gphp_registration.constants+n,left,"%s%s=%lld",n?",":"",name,(long long)value);
    if (wrote<0 || (size_t)wrote>=left) gphp_registration.failed=1;
    else gphp_registration.used+=(size_t)wrote;
}
#define PHP_FUNCTION(name) void zif_##name(gphp_call *call)
#define PHP_FE(name, arginfo) {#name,zif_##name},
#define PHP_FE_END {NULL,NULL}
#define ZEND_FE PHP_FE
#define ZEND_FE_END PHP_FE_END
#define ZEND_FUNCTION PHP_FUNCTION
#define ZEND_BEGIN_ARG_INFO(...)
#define ZEND_BEGIN_ARG_WITH_RETURN_TYPE_INFO_EX(...)
#define ZEND_BEGIN_ARG_WITH_RETURN_TYPE_MASK_EX(...)
#define ZEND_ARG_TYPE_INFO_WITH_DEFAULT_VALUE(...)
#define ZEND_BEGIN_ARG_INFO_EX(...)
#define ZEND_ARG_INFO(...)
#define ZEND_ARG_TYPE_INFO(...)
#define ZEND_END_ARG_INFO()
#define ZEND_PARSE_PARAMETERS_NONE() do { if (call->argc) return; } while(0)
#define ZEND_PARSE_PARAMETERS_START(lo,hi) if (call->argc < (lo) || call->argc > (hi)) return;
#define Z_PARAM_OPTIONAL
#define Z_PARAM_STRING(s,n) do { if(call->next < call->argc) { (s)=call->argv[call->next]; (n)=call->lengths[call->next++]; } } while(0);
#define Z_PARAM_LONG(x) do { if(call->next < call->argc) { int i=call->next++; char *end; errno=0; (x)=strtoll(call->argv[i],&end,10); if(errno || !call->lengths[i] || end!=call->argv[i]+call->lengths[i]) return; } } while(0);
#define Z_PARAM_BOOL(x) do { if (call->next < call->argc) { int i=call->next++; (x)=call->lengths[i]!=0 && !(call->lengths[i]==1 && call->argv[i][0]=='0'); } } while(0);
#define Z_PARAM_DOUBLE(x) do { if(call->next < call->argc) { int i=call->next++; char *end; errno=0; (x)=strtod(call->argv[i],&end); if(errno || !call->lengths[i] || end!=call->argv[i]+call->lengths[i]) return; } } while(0);
#define ZEND_PARSE_PARAMETERS_END() if (call->next != call->argc) return;
static inline void gphp_return(gphp_call *c, int kind, const void *src, size_t n) {
    if (n >= (size_t)c->capacity) return;
    c->out[0]=kind;
    if (n) memcpy(c->out+1,src,n);
    c->result=(int)n+1;
}
static inline void gphp_argument_error(gphp_call *c, unsigned arg, const char *fmt, ...) {
    char text[1024];
    int pos=snprintf(text,sizeof text,"Argument #%u ",arg);
    va_list ap;
    va_start(ap,fmt);
    vsnprintf(text+pos,sizeof(text)-pos,fmt,ap);
    va_end(ap);
    gphp_return(c,'V',text,strlen(text));
}
#define zend_argument_value_error(n,...) gphp_argument_error(call,n,__VA_ARGS__)
#define RETURN_THROWS() return
#define RETURN_DOUBLE(x) do {char gphp_buf[64];int gphp_n=snprintf(gphp_buf,sizeof gphp_buf,"%.17g",(double)(x));if(gphp_n>0 && gphp_n<(int)sizeof gphp_buf)gphp_return(call,'d',gphp_buf,gphp_n);return;} while(0)
#define RETURN_STRINGL(s,n) do {gphp_return(call,'s',(s),(n));return;} while(0)
#define RETURN_STRING(s) RETURN_STRINGL(s,strlen(s))
#define RETURN_LONG(x) do {char gphp_buf[32];int gphp_n=snprintf(gphp_buf,sizeof gphp_buf,"%lld",(long long)(x));gphp_return(call,'i',gphp_buf,gphp_n);return;} while(0)
#define RETURN_BOOL(x) do {gphp_return(call,(x)?'t':'f',NULL,0);return;} while(0)
#define RETURN_TRUE RETURN_BOOL(1)
#define RETURN_FALSE RETURN_BOOL(0)
#define RETURN_NULL() do {gphp_return(call,'n',NULL,0);return;} while(0)
#define ZEND_GET_MODULE(name) static const zend_module_entry *gphp_module(void) {return &name##_module_entry;}
#endif
