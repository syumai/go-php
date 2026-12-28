#ifndef GPHP_PHP_H
#define GPHP_PHP_H
/* gphp extension SDK v1. Only values cross the boundary, never Zend pointers. */
#include <stdint.h>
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
    void *minit, *mshutdown, *rinit, *rshutdown, *info;
    const char *version;
    int flags;
} zend_module_entry;
#define STANDARD_MODULE_HEADER 1
#define STANDARD_MODULE_PROPERTIES 0
#define PHP_FUNCTION(name) void zif_##name(gphp_call *call)
#define PHP_FE(name, arginfo) {#name,zif_##name},
#define PHP_FE_END {NULL,NULL}
#define ZEND_FE PHP_FE
#define ZEND_FE_END PHP_FE_END
#define ZEND_BEGIN_ARG_INFO_EX(...)
#define ZEND_ARG_INFO(...)
#define ZEND_ARG_TYPE_INFO(...)
#define ZEND_END_ARG_INFO()
#define ZEND_PARSE_PARAMETERS_NONE() do { if (call->argc) return; } while(0)
#define ZEND_PARSE_PARAMETERS_START(lo,hi) if (call->argc < (lo) || call->argc > (hi)) return;
#define Z_PARAM_OPTIONAL
#define Z_PARAM_STRING(s,n) do { if(call->next < call->argc) { (s)=call->argv[call->next]; (n)=call->lengths[call->next++]; } } while(0);
#define Z_PARAM_LONG(x) do { if(call->next < call->argc) { int i=call->next++; char *end; errno=0; (x)=strtoll(call->argv[i],&end,10); if(errno || !call->lengths[i] || end!=call->argv[i]+call->lengths[i]) return; } } while(0);
#define ZEND_PARSE_PARAMETERS_END() if (call->next != call->argc) return;
static inline void gphp_return(gphp_call *c, int kind, const void *src, size_t n) {
    if (n >= (size_t)c->capacity) return;
    c->out[0]=kind;
    if (n) memcpy(c->out+1,src,n);
    c->result=(int)n+1;
}
#define RETURN_STRINGL(s,n) do {gphp_return(call,'s',(s),(n));return;} while(0)
#define RETURN_STRING(s) RETURN_STRINGL(s,strlen(s))
#define RETURN_LONG(x) do {char gphp_buf[32];int gphp_n=snprintf(gphp_buf,sizeof gphp_buf,"%lld",(long long)(x));gphp_return(call,'i',gphp_buf,gphp_n);return;} while(0)
#define RETURN_BOOL(x) do {gphp_return(call,(x)?'t':'f',NULL,0);return;} while(0)
#define RETURN_TRUE RETURN_BOOL(1)
#define RETURN_FALSE RETURN_BOOL(0)
#define RETURN_NULL() do {gphp_return(call,'n',NULL,0);return;} while(0)
#define ZEND_GET_MODULE(name) static const zend_module_entry *gphp_module(void) {return &name##_module_entry;}
#endif
