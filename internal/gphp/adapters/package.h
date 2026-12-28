/* Only for the supported scalar API of the pinned LZF and UUID releases.
 * Their module hooks expose filters, constants and phpinfo in Zend. The
 * SDK exports functions only and does not run these hooks. */
#include "php.h"
#include <limits.h>
#define PHP_VERSION_ID 80601
#define SUCCESS 0
#define FAILURE -1
#define PHP_MINIT(name) NULL
#define PHP_MSHUTDOWN(name) NULL
#define PHP_MINFO(name) NULL
#define PHP_MINIT_FUNCTION(name) int gphp_init_##name(int module_number)
#define PHP_MSHUTDOWN_FUNCTION(name) int gphp_shutdown_##name(void)
#define PHP_RINIT_FUNCTION(name) int gphp_request_##name(void)
#define PHP_RSHUTDOWN_FUNCTION(name) int gphp_end_##name(void)
#define PHP_MINFO_FUNCTION(name) void gphp_info_##name(void)
#define php_info_print_table_start()
#define php_info_print_table_header(...)
#define php_info_print_table_row(...)
#define php_info_print_table_end()
#define REGISTER_LONG_CONSTANT(...)
#define ZEND_BEGIN_ARG_WITH_RETURN_TYPE_INFO_EX(...)
#define ZEND_BEGIN_ARG_WITH_RETURN_TYPE_MASK_EX(...)
#define ZEND_ARG_TYPE_INFO_WITH_DEFAULT_VALUE(...)
#define ZEND_FUNCTION PHP_FUNCTION
#define zend_argument_value_error(...)
#define RETURN_THROWS() return
#define ZEND_NUM_ARGS() call
#define zend_parse_parameters_none() (call->argc == 0 ? SUCCESS : FAILURE)
#define zend_parse_parameters(c,fmt,...) gphp_parse_impl(c,fmt,__VA_ARGS__)
#include <stdarg.h>
static int gphp_parse_impl(gphp_call *c, const char *fmt, ...) {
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
#ifdef HAVE_UUID
            *va_arg(ap, const char **) = c->argv[i];
#else
            *va_arg(ap, char **) = c->argv[i];
#endif
            *va_arg(ap, size_t *) = c->lengths[i];
        } else if (*fmt == 'l') {
            char *end;
            errno = 0;
            zend_long value = strtoll(c->argv[i], &end, 10);
            if (errno || !c->lengths[i] || end != c->argv[i]+c->lengths[i]) goto done;
            *va_arg(ap, zend_long *) = value;
        } else goto done;
        i++;
    }
    if (i == c->argc) result = SUCCESS;
done:
    va_end(ap);
    return result;
}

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
#define RETVAL_STRINGL(s,n) gphp_return(call,'s',s,n)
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
