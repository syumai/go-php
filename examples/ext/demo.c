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

PHP_METHOD(Demo, scale) {
    double value;
    bool twice = false;
    ZEND_PARSE_PARAMETERS_START(1, 2)
        Z_PARAM_DOUBLE(value)
        Z_PARAM_OPTIONAL
        Z_PARAM_BOOL(twice)
    ZEND_PARSE_PARAMETERS_END();
    RETURN_DOUBLE(twice ? value * 2 : value);
}

static const zend_function_entry methods[] = {
    PHP_ME(Demo, scale, NULL, ZEND_ACC_PUBLIC | ZEND_ACC_STATIC)
    PHP_FE_END
};

PHP_MINIT_FUNCTION(demo) {
    zend_class_entry ce;
    INIT_CLASS_ENTRY(ce, "Demo", methods);
    if (!zend_register_internal_class(&ce)) return FAILURE;
    REGISTER_LONG_CONSTANT("DEMO_ANSWER", 42, CONST_PERSISTENT);
    return SUCCESS;
}

static const zend_function_entry functions[] = {
    PHP_FE(demo_join, NULL)
    PHP_FE(demo_answer, NULL)
    PHP_FE_END
};

zend_module_entry demo_module_entry = {
    STANDARD_MODULE_HEADER, "demo", functions,
    PHP_MINIT(demo), NULL, NULL, NULL, NULL, "1.0", STANDARD_MODULE_PROPERTIES
};
ZEND_GET_MODULE(demo)
