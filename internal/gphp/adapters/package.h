/* Only for the supported scalar API of the pinned Base58, Stem, LZF and UUID releases.
 * UUID registers integer constants through MINIT. Stream filters and
 * phpinfo rows are outside the native SDK. */
#ifdef HAVE_UUID
#define GPHP_CONST_STRING_ARGS
#endif
#include "php.h"
#include <limits.h>
#define PHP_VERSION_ID 80601
#define PHP_MSHUTDOWN(name) NULL
#define PHP_MINFO(name) NULL
#define PHP_MSHUTDOWN_FUNCTION(name) int gphp_shutdown_##name(void)
#define PHP_RINIT_FUNCTION(name) int gphp_request_##name(void)
#define PHP_RSHUTDOWN_FUNCTION(name) int gphp_end_##name(void)
#define PHP_MINFO_FUNCTION(name) void gphp_info_##name(void)
#define php_info_print_table_start()
#define php_info_print_table_header(...)
#define php_info_print_table_row(...)
#define php_info_print_table_end()
#ifdef HAVE_UUID
#include <uuid/uuid.h>
#ifndef UUID_TYPE_DCE_TIME
#define UUID_TYPE_DCE_TIME 1
#define UUID_TYPE_DCE_RANDOM 4
#endif
#else
typedef struct gphp_unused_factory php_stream_filter_factory;
#define php_stream_filter_register_factory(...)
#define php_stream_filter_unregister_factory(...)
#define php_error(...)
#define MAX(a,b) ((a)>(b)?(a):(b))
#define MIN(a,b) ((a)<(b)?(a):(b))
#define efree free
#define emalloc(n) malloc((n)+1)
/* Zend allocation helpers bail out on failure. Return from the PHP
 * handler before the original code can dereference a null buffer. */
#define safe_emalloc(n,m,k) safe_erealloc(NULL,n,m,k)
#define safe_erealloc(p,n,m,k) ({ \
    void *old = (p); \
    void *buf = (n) <= 65536 / (m) ? realloc(old,(n)*(m)+(k)) : NULL; \
    if (!buf) { free(old); return; } \
    buf; \
})
#endif

#ifdef HAVE_BASE58
#include <math.h>
/* libbase58 takes a writable size_t*. A guest string stores its length
 * in 32 bits. Lend the input bytes but keep the native size on the stack. */
typedef struct { size_t len; char *val; } gphp_native_string;
typedef zend_string gphp_guest_string;
#define zend_string gphp_native_string
#undef ZSTR_LEN
#define ZSTR_LEN(s) ((s)->len)
#undef Z_PARAM_STR
#define Z_PARAM_STR(s) gphp_native_string input_##s; GPHP_PARAM( \
    gphp_guest_string *guest = Z_TYPE_P(arg_)==IS_STRING ? Z_STR_P(arg_) : NULL; \
    if (!guest || guest->len > 4096) return; \
    if (!guest->len) RETURN_STRING(""); \
    input_##s.len = guest->len; input_##s.val = guest->val; s = &input_##s; )
static inline gphp_native_string *gphp_alloc_string(size_t n) {
    gphp_native_string *s = calloc(1,sizeof(*s)+n+1);
    if (s) { s->len=n; s->val=(char *)(s+1); }
    return s;
}
#define zend_string_alloc(n,p) ({gphp_native_string *s_=gphp_alloc_string(n); if (!s_) return; s_;})
#define zend_string_init(data,n,p) ({gphp_native_string *s_=gphp_alloc_string(n); if (s_) memcpy(s_->val,data,n); s_;})
#define zend_string_free free
#define RETURN_STR(s) do { if (s) {RETVAL_STRINGL((s)->val,(s)->len); free(s);} return; } while(0)
#undef emalloc
#define emalloc(n) ({void *p_=malloc(n); if(!p_) return; p_;})
#define php_error_docref(...)
#endif

#ifdef COMPILE_DL_STEM
// PECL stem uses PHP 5 int lengths and host long language identifiers.
#define INTERNAL_FUNCTION_PARAMETERS gphp_call *call
#define INTERNAL_FUNCTION_PARAM_PASSTHRU call
#define TSRMLS_CC
#define php_info_print_table_colspan_header(...)
static inline void php_strtolower(unsigned char *p, int n) {
    for (int i=0; i<n; i++) if (p[i]>='A' && p[i]<='Z') p[i]+='a'-'A';
}
static inline int stem_parse(gphp_call *c, const char *fmt, ...) {
    va_list ap;
    va_start(ap,fmt);
    int rc=FAILURE;
    zend_long id;
    if (!strcmp(fmt,"l")) {
        if (gphp_parse_impl(c,"l",&id)==SUCCESS) {
            *va_arg(ap,int *)=id;
            rc=SUCCESS;
        }
    } else if (!strcmp(fmt,"s|l")) {
        char **s=va_arg(ap,char **);
        int *len=va_arg(ap,int *);
        long *lang=va_arg(ap,long *);
        size_t n;
        if (gphp_parse_impl(c,"s|l",s,&n,&id)==SUCCESS && n<=4096) {
            *len=(int)n;
            if (c->argc==2) *lang=id;
            rc=SUCCESS;
        }
    }
    va_end(ap);
    return rc;
}
#undef zend_parse_parameters
#define zend_parse_parameters(c,fmt,...) stem_parse(call,fmt,__VA_ARGS__)
#undef RETVAL_STRINGL
#define RETVAL_STRINGL(s,n,dup) gphp_return(call,'s',s,n)
#undef RETURN_STRINGL
#define RETURN_STRINGL(s,n,dup) do { RETVAL_STRINGL(s,n,dup); return; } while(0)
#endif
