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

ZEND_BEGIN_ARG_INFO_EX(arginfo_demo_total, 0, 0, 2)
    ZEND_ARG_INFO(0, values)
    ZEND_ARG_INFO(1, total)
ZEND_END_ARG_INFO()

PHP_FUNCTION(demo_total) {
    HashTable *values;
    zval *total, *item;
    ZEND_PARSE_PARAMETERS_START(2, 2)
        Z_PARAM_ARRAY_HT(values)
        Z_PARAM_ZVAL(total)
    ZEND_PARSE_PARAMETERS_END();
    if (Z_TYPE_P(total) != IS_LONG) {
        zend_argument_value_error(2, "must be an integer");
        RETURN_THROWS();
    }
    int64_t sum = Z_LVAL_P(total);
    ZEND_HASH_FOREACH_VAL(values, item) {
        ZVAL_DEREF(item);
        if (!item || Z_TYPE_P(item) != IS_LONG) RETURN_FALSE;
        sum += Z_LVAL_P(item);
    } ZEND_HASH_FOREACH_END();
    if (sum < INT32_MIN || sum > INT32_MAX) RETURN_FALSE;
    ZVAL_LONG(total, sum);
    RETURN_LONG(zend_hash_num_elements(values));
}

PHP_FUNCTION(demo_length) {
    zend_string *text;
    ZEND_PARSE_PARAMETERS_START(1, 1)
        Z_PARAM_STR(text)
    ZEND_PARSE_PARAMETERS_END();
    RETURN_LONG(ZSTR_LEN(text));
}

PHP_FUNCTION(demo_lookup) {
    HashTable *map;
    zend_string *key;
    if (zend_parse_parameters(ZEND_NUM_ARGS(), "hS", &map, &key) != SUCCESS) return;
    zval *value = zend_hash_str_find(map, ZSTR_VAL(key), ZSTR_LEN(key));
    if (!value || Z_TYPE_P(value) != IS_STRING) RETURN_NULL();
    RETURN_STR_COPY(Z_STR_P(value));
}

static const zend_function_entry functions[] = {
    PHP_FE(demo_lookup, NULL)
    PHP_FE(demo_total, arginfo_demo_total)
    PHP_FE(demo_length, NULL)
    PHP_FE(demo_join, NULL)
    PHP_FE(demo_answer, NULL)
    PHP_FE_END
};

zend_module_entry demo_module_entry = {
    STANDARD_MODULE_HEADER, "demo", functions,
    PHP_MINIT(demo), NULL, NULL, NULL, NULL, "1.0", STANDARD_MODULE_PROPERTIES
};
ZEND_GET_MODULE(demo)
