/* Only for the supported scalar API of the pinned LZF and UUID releases.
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
