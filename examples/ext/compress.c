#include <php.h>
#include <zlib.h>

PHP_FUNCTION(demo_compress) {
    char *data;
    size_t length;
    zend_long level = Z_DEFAULT_COMPRESSION;
    ZEND_PARSE_PARAMETERS_START(1, 2)
        Z_PARAM_STRING(data, length)
        Z_PARAM_OPTIONAL
        Z_PARAM_LONG(level)
    ZEND_PARSE_PARAMETERS_END();
    unsigned char compressed[65535];
    uLongf size = sizeof compressed;
    if (level < -1 || level > 9 ||
        compress2(compressed, &size, (const Bytef *)data, length, (int)level) != Z_OK) {
        RETURN_FALSE;
    }
    RETURN_STRINGL(compressed, size);
}

static const zend_function_entry functions[] = {
    PHP_FE(demo_compress, NULL)
    PHP_FE_END
};

zend_module_entry compress_module_entry = {
    STANDARD_MODULE_HEADER, "compress", functions,
    NULL, NULL, NULL, NULL, NULL, "1.0", STANDARD_MODULE_PROPERTIES
};
ZEND_GET_MODULE(compress)
