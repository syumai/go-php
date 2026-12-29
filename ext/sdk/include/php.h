#ifndef GPHP_PHP_H
#define GPHP_PHP_H
/* gphp extension SDK v3. Native pointers are borrowed only during the call. */
#include <stdint.h>
#include <inttypes.h>
#include <stdbool.h>
#include <stdarg.h>
#define ZEND_LONG_FMT "%" PRId32
#include <stdlib.h>
#include <stdio.h>
#include <string.h>
#include <errno.h>
#include "gphp_memory.h"
typedef struct { const char *name; void (*handler)(gphp_call *); const unsigned char *refs; } zend_function_entry;
typedef struct {
    int abi;
    const char *name;
    const zend_function_entry *functions;
    int (*minit)(int);
    void *mshutdown, *rinit, *rshutdown, *info;
    const char *version;
    int flags;
} zend_module_entry;
#define STANDARD_MODULE_HEADER 3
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
#define PHP_ME(cls,name,arginfo,flags) {#name,((flags)&ZEND_ACC_STATIC) ? zim_##cls##_##name : NULL,arginfo},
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
#define PHP_FE(name, arginfo) {#name,zif_##name,arginfo},
#define PHP_FE_END {NULL,NULL,NULL}
#define ZEND_FE PHP_FE
#define ZEND_FE_END PHP_FE_END
#define ZEND_FUNCTION PHP_FUNCTION
#define ZEND_BEGIN_ARG_INFO(name,...) static const unsigned char name[]={
#define ZEND_BEGIN_ARG_WITH_RETURN_TYPE_INFO_EX ZEND_BEGIN_ARG_INFO
#define ZEND_BEGIN_ARG_WITH_RETURN_TYPE_MASK_EX ZEND_BEGIN_ARG_INFO
#define ZEND_BEGIN_ARG_INFO_EX ZEND_BEGIN_ARG_INFO
#define ZEND_ARG_INFO(ref,...) (ref),
#define ZEND_ARG_TYPE_INFO ZEND_ARG_INFO
#define ZEND_ARG_TYPE_INFO_WITH_DEFAULT_VALUE ZEND_ARG_INFO
#define ZEND_END_ARG_INFO() 255};
#define ZEND_NUM_ARGS() (call->argc)
#define ZEND_PARSE_PARAMETERS_NONE() do { if (call->argc) return; } while(0)
#define ZEND_PARSE_PARAMETERS_START(lo,hi) if (call->argc < (lo) || call->argc > (hi)) return;
#define Z_PARAM_OPTIONAL
#define GPHP_PARAM(body) do { if(call->next<call->argc) { int gphp_index=call->next++; \
    zval *arg_=gphp_deref(call->args+gphp_index); if (!arg_) return; body } } while(0);
#define Z_PARAM_ZVAL(z) GPHP_PARAM((z)=arg_;)
#define Z_PARAM_ARRAY(z) GPHP_PARAM(if(Z_TYPE_P(arg_)!=IS_ARRAY)return; (z)=arg_;)
#define Z_PARAM_ARRAY_HT(ht) GPHP_PARAM(if(Z_TYPE_P(arg_)!=IS_ARRAY || !((ht)=Z_ARRVAL_P(arg_)))return;)
#define Z_PARAM_STR(s) GPHP_PARAM(if(Z_TYPE_P(arg_)!=IS_STRING || !((s)=Z_STR_P(arg_)))return;)
static inline char *gphp_text(gphp_call *c,int i,size_t *n) {
    zval *z=gphp_deref(c->args+i);
    if(!z) return NULL;
    char *buf=c->numbers[i];
    switch(Z_TYPE_P(z)) {
    case IS_STRING: {
        zend_string *s=Z_STR_P(z);
        if (!s) return NULL;
        *n=s->len;
        return s->val;
    }
    case IS_FALSE: *n=0; buf[0]=0; break;
    case IS_TRUE: *n=1; strcpy(buf,"1"); break;
    case IS_LONG: *n=snprintf(buf,64,"%" PRId32,Z_LVAL_P(z));break;
    case IS_DOUBLE: *n=snprintf(buf,64,"%.14g",Z_DVAL_P(z));break;
    default: return NULL;
    }
    return buf;
}
static inline int gphp_long(gphp_call *c,int i,zend_long *out) {
    zval *z=gphp_deref(c->args+i);
    if(z && Z_TYPE_P(z)==IS_LONG){*out=Z_LVAL_P(z);return SUCCESS;}
    size_t n;
    char *s=gphp_text(c,i,&n),*end;
    if(!s || !n)return FAILURE;
    errno=0;
    long long v=strtoll(s,&end,10);
    if(errno || end!=s+n || v<INT32_MIN || v>INT32_MAX)return FAILURE;
    *out=(zend_long)v;
    return SUCCESS;
}
#define Z_PARAM_STRING(s,n) GPHP_PARAM(if(!((s)=gphp_text(call,gphp_index,&(n))))return;)
#define Z_PARAM_LONG(x) GPHP_PARAM(if(gphp_long(call,gphp_index,&(x))!=SUCCESS)return;)
#define Z_PARAM_BOOL(x) GPHP_PARAM(if(Z_TYPE_P(arg_)==IS_DOUBLE){(x)=Z_DVAL_P(arg_)!=0;}else{size_t len_;char *s_=gphp_text(call,gphp_index,&len_);if(!s_)return;(x)=len_!=0 && !(len_==1 && *s_=='0');})
#define Z_PARAM_DOUBLE(x) GPHP_PARAM(if(Z_TYPE_P(arg_)==IS_DOUBLE){(x)=Z_DVAL_P(arg_);}else{size_t len_;char *s_=gphp_text(call,gphp_index,&len_);char *end_;if(!s_||!len_)return;errno=0;(x)=strtod(s_,&end_);if(errno||end_!=s_+len_)return;})
#define ZEND_PARSE_PARAMETERS_END() if (call->next != call->argc) return;
#define zend_parse_parameters_none() (call->argc == 0 ? SUCCESS : FAILURE)
#define zend_parse_parameters(c,fmt,...) gphp_parse_impl(call,fmt,__VA_ARGS__)
#include <stdarg.h>
static inline int gphp_parse_impl(gphp_call *c, const char *fmt, ...) {
    va_list ap;
    va_start(ap, fmt);
    int i = 0, optional = 0, result = FAILURE;
    for (; *fmt; fmt++) {
        if (*fmt == '|') { optional = 1; continue; }
        if (i == c->argc) {
            if (optional) result = SUCCESS;
            goto done;
        }
        if (*fmt == 's') {
            size_t length;
            char *text=gphp_text(c,i,&length);
            if (!text) goto done;
#ifdef GPHP_CONST_STRING_ARGS
            *va_arg(ap, const char **) = text;
#else
            *va_arg(ap, char **) = text;
#endif
            *va_arg(ap,size_t *)=length;
        } else if (*fmt == 'l') {
            if(gphp_long(c,i,va_arg(ap,zend_long *))!=SUCCESS)goto done;
        } else {
            zval *arg=gphp_deref(c->args+i);
            if(!arg)goto done;
            switch (*fmt) {
            case 'z': *va_arg(ap,zval **)=arg; break;
            case 'a':
                if(Z_TYPE_P(arg)!=IS_ARRAY)goto done;
                *va_arg(ap,zval **)=arg; break;
            case 'h':
                if(Z_TYPE_P(arg)!=IS_ARRAY || !Z_ARRVAL_P(arg))goto done;
                *va_arg(ap,HashTable **)=Z_ARRVAL_P(arg); break;
            case 'S':
                if(Z_TYPE_P(arg)!=IS_STRING || !Z_STR_P(arg))goto done;
                *va_arg(ap,zend_string **)=Z_STR_P(arg); break;
            case 'd':
                if(Z_TYPE_P(arg)!=IS_DOUBLE && Z_TYPE_P(arg)!=IS_LONG)goto done;
                *va_arg(ap,double *)=Z_TYPE_P(arg)==IS_DOUBLE?Z_DVAL_P(arg):Z_LVAL_P(arg); break;
            case 'b':
                if(Z_TYPE_P(arg)!=IS_TRUE && Z_TYPE_P(arg)!=IS_FALSE)goto done;
                *va_arg(ap,bool *)=Z_TYPE_P(arg)==IS_TRUE; break;
            default: goto done;
            }
        }
        i++;
    }
    if (i == c->argc) result = SUCCESS;
done:
    va_end(ap);
    return result;
}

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
#define return_value (call->retval)
#define RETVAL_LONG(x) ZVAL_LONG(return_value,x)
#define RETVAL_DOUBLE(x) ZVAL_DOUBLE(return_value,x)
#define RETVAL_BOOL(x) ZVAL_BOOL(return_value,x)
#define RETVAL_NULL() ZVAL_NULL(return_value)
#define RETVAL_STRINGL(s,n) gphp_return(call,'s',s,n)
#define RETVAL_STRING(s) RETVAL_STRINGL(s,strlen(s))
#define RETURN_DOUBLE(x) do {RETVAL_DOUBLE(x);return;} while(0)
#define RETURN_STRINGL(s,n) do {RETVAL_STRINGL(s,n);return;} while(0)
#define RETURN_STRING(s) RETURN_STRINGL(s,strlen(s))
#define RETURN_STR_COPY(s) RETURN_STRINGL(ZSTR_VAL(s),ZSTR_LEN(s))
#define RETURN_LONG(x) do {RETVAL_LONG(x);return;} while(0)
#define RETURN_BOOL(x) do {RETVAL_BOOL(x);return;} while(0)
#define RETURN_TRUE RETURN_BOOL(1)
#define RETURN_FALSE RETURN_BOOL(0)
#define RETURN_NULL() do {RETVAL_NULL();return;} while(0)
#define ZEND_GET_MODULE(name) static const zend_module_entry *gphp_module(void) {return &name##_module_entry;}
#endif
