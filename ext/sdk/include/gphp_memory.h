#ifndef GPHP_MEMORY_H
#define GPHP_MEMORY_H
/* Layout asserted at guest compile time in php-wasm/pecl/sdk.h.
 * All embedded pointers are wasm32 offsets, including on 64-bit hosts. */
typedef int32_t zend_long;
typedef uint32_t zend_ulong;
typedef struct {
    union { zend_long lval; double dval; uint32_t offset; } value;
    uint32_t type_info, extra;
} zval;
typedef struct { uint32_t gc[2], hash, len; char val[]; } zend_string;
typedef struct { uint32_t gc[2], flags, mask, data, used, count; } HashTable;
typedef HashTable zend_array;
typedef struct { zval val; uint32_t h, key; } Bucket;
_Static_assert(sizeof(zval)==16 && sizeof(Bucket)==24, "wasm32 value layout");
enum { IS_UNDEF, IS_NULL, IS_FALSE, IS_TRUE, IS_LONG, IS_DOUBLE, IS_STRING,
       IS_ARRAY, IS_OBJECT, IS_RESOURCE, IS_REFERENCE };

typedef struct {
    int argc, next, result;
    zval *args, *retval;
    unsigned char *memory, *out;
    uint32_t size, capacity;
    char numbers[32][64];
} gphp_call;

/* Each adapter serializes its calls. The current view expires before the
 * interpreter can resume, grow memory or run another PHP request. */
static _Thread_local gphp_call *gphp_current;
static inline void *gphp_at(uint32_t off, size_t n, size_t align) {
    gphp_call *c=gphp_current;
    if (!c || !off || off%align || off>c->size || n>c->size-off) return NULL;
    return c->memory+off;
}
#define Z_TYPE_P(z) ((int)((z)->type_info & 255))
#define Z_TYPE(z) Z_TYPE_P(&(z))
#define Z_LVAL_P(z) ((z)->value.lval)
#define Z_LVAL(z) Z_LVAL_P(&(z))
#define Z_DVAL_P(z) ((z)->value.dval)
#define Z_DVAL(z) Z_DVAL_P(&(z))
#define Z_ISREF_P(z) (Z_TYPE_P(z)==IS_REFERENCE)
static inline zval *gphp_deref(zval *z) {
    if (!z || !Z_ISREF_P(z)) return z;
    unsigned char *ref=gphp_at(z->value.offset,24,8);
    return ref ? (zval *)(ref+8) : NULL;
}
#define ZVAL_DEREF(z) ((z)=gphp_deref(z))
static inline zend_string *gphp_string(uint32_t off) {
    zend_string *s=gphp_at(off,sizeof(zend_string),4);
    if (!s || s->len>=gphp_current->size-off-sizeof(*s)) return NULL;
    return s;
}
#define ZSTR_VAL(s) ((s)->val)
#define ZSTR_LEN(s) ((size_t)(s)->len)
#define Z_STR_P(z) gphp_string((z)->value.offset)
#define Z_STRVAL_P(z) ZSTR_VAL(Z_STR_P(z))
#define Z_STRLEN_P(z) ZSTR_LEN(Z_STR_P(z))
#define Z_STR(z) Z_STR_P(&(z))
#define Z_STRVAL(z) Z_STRVAL_P(&(z))
#define Z_STRLEN(z) Z_STRLEN_P(&(z))
#define Z_ARRVAL_P(z) ((HashTable*)gphp_at((z)->value.offset,sizeof(HashTable),4))
#define Z_ARRVAL(z) Z_ARRVAL_P(&(z))
#define zend_hash_num_elements(ht) ((ht)->count)
static inline zval *gphp_item(HashTable *ht, uint32_t i, zend_ulong *idx, zend_string **key) {
    if (!ht || i>=ht->used) return NULL;
    int packed=ht->flags & 4;
    size_t stride=packed ? sizeof(zval) : sizeof(Bucket);
    unsigned char *data=gphp_at(ht->data,(size_t)ht->used*stride,8);
    if (!data) return NULL;
    zval *z=(zval *)(data+i*stride);
    if (Z_TYPE_P(z)==IS_UNDEF) return NULL;
    if (idx) *idx=packed ? i : ((Bucket*)z)->h;
    if (key) *key=packed ? NULL : gphp_string(((Bucket*)z)->key);
    return z;
}
#define GPHP_FOREACH(ht,idx,key,z) do { HashTable *gphp_ht=(ht); \
    for(uint32_t gphp_i=0;gphp_ht && gphp_i<gphp_ht->used;gphp_i++){ \
    (z)=gphp_item(gphp_ht,gphp_i,idx,key); if (!(z)) continue;
#define ZEND_HASH_FOREACH_VAL(ht,z) GPHP_FOREACH(ht,NULL,NULL,z)
#define ZEND_HASH_FOREACH_KEY_VAL(ht,idx,key,z) GPHP_FOREACH(ht,&(idx),&(key),z)
#define ZEND_HASH_FOREACH_END() } } while(0)
static inline zval *zend_hash_str_find(HashTable *ht,const char *name,size_t len) {
    for(uint32_t i=0;ht && i<ht->used;i++){
        zend_string *k=NULL;
        zval *z=gphp_item(ht,i,NULL,&k);
        if(z && k && k->len==len && !memcmp(k->val,name,len)) return z;
    }
    return NULL;
}
static inline zval *zend_hash_index_find(HashTable *ht,zend_ulong index) {
    if (ht && (ht->flags & 4)) return gphp_item(ht,index,NULL,NULL);
    for(uint32_t i=0;ht && i<ht->used;i++){
        zend_ulong id;
        zend_string *k=NULL;
        zval *z=gphp_item(ht,i,&id,&k);
        if(z && !k && id==index) return z;
    }
    return NULL;
}
static inline int gphp_scalar(zval *z, uint32_t type) {
    if (!z || Z_TYPE_P(z)>IS_DOUBLE) return 0;
    if (gphp_current && z!=gphp_current->retval && Z_TYPE_P(z)!=type &&
        !((type==IS_FALSE || type==IS_TRUE) && (Z_TYPE_P(z)==IS_FALSE || Z_TYPE_P(z)==IS_TRUE))) return 0;
    z->type_info=type;
    if (gphp_current && z==gphp_current->retval) gphp_current->result=0;
    return 1;
}
#define ZVAL_LONG(z,n) do {zval *gphp_z=(z); zend_long v_=(n); if(gphp_scalar(gphp_z,IS_LONG)) Z_LVAL_P(gphp_z)=v_;} while(0)
#define ZVAL_DOUBLE(z,n) do {zval *gphp_z=(z); double v_=(n); if(gphp_scalar(gphp_z,IS_DOUBLE)) Z_DVAL_P(gphp_z)=v_;} while(0)
#define ZVAL_BOOL(z,n) ((void)gphp_scalar(z,(n)?IS_TRUE:IS_FALSE))
#define ZVAL_NULL(z) ((void)gphp_scalar(z,IS_NULL))
#endif
