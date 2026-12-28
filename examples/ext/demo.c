#include <php.h>

PHP_FUNCTION(demo_join) {
    char *left, *right;
    size_t a, b;
    ZEND_PARSE_PARAMETERS_START(2, 2)
        Z_PARAM_STRING(left, a)
        Z_PARAM_STRING(right, b)
    ZEND_PARSE_PARAMETERS_END();
    char joined[4096];
    if (a + b > sizeof joined) RETURN_FALSE;
    memcpy(joined, left, a);
    memcpy(joined + a, right, b);
    RETURN_STRINGL(joined, a + b);
}

PHP_FUNCTION(demo_answer) {
    ZEND_PARSE_PARAMETERS_NONE();
    RETURN_LONG(42);
}

static const zend_function_entry functions[] = {
    PHP_FE(demo_join, NULL)
    PHP_FE(demo_answer, NULL)
    PHP_FE_END
};

zend_module_entry demo_module_entry = {
    STANDARD_MODULE_HEADER, "demo", functions,
    NULL, NULL, NULL, NULL, NULL, "1.0", STANDARD_MODULE_PROPERTIES
};
ZEND_GET_MODULE(demo)
