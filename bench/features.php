<?php
// Loaded after wp-settings.php by the benchmark. Timings exclude validation.
function measure_feature($name, $n, $operation, $check) {
    global $features;
    $start = hrtime(true);
    for ($i = 0; $i < $n; ++$i) {
        $value = $operation($i);
    }
    $elapsed = hrtime(true) - $start;
    if (!$check($value)) {
        throw new RuntimeException("Unexpected result for $name");
    }
    $features[$name] = [$n, $elapsed, hash('sha256', serialize($value))];
}

$features = [];
$paragraphs = str_repeat("Read a paragraph about WordPress.\n\n", 20);
measure_feature('Article', 80, fn() => apply_filters('the_content', $paragraphs),
    fn($html) => substr_count($html, '<p>') === 20);

$blocks = str_repeat("<!-- wp:paragraph --><p>WordPress</p><!-- /wp:paragraph -->", 40);
measure_feature('Blocks', 20, fn() => do_blocks($blocks),
    fn($html) => $html === str_repeat('<p>WordPress</p>', 40));

add_shortcode('card', static fn($args) => '<b>'.esc_html($args['title']).'</b>');
$cards = str_repeat('[card title="A & B"]', 40);
measure_feature('Shortcodes', 60, fn() => do_shortcode($cards),
    fn($html) => $html === str_repeat('<b>A &amp; B</b>', 40));

$body = str_repeat('<p onclick="x()">Safe <strong>text</strong></p><script>bad()</script>', 20);
measure_feature('Sanitize', 50, fn() => wp_kses_post($body),
    fn($html) => $html === str_repeat('<p>Safe <strong>text</strong></p>bad()', 20));

$posts = [];
for ($i = 1; $i <= 1000; $i++) {
    $posts[] = new WP_Post((object)[
        'ID'=>$i, 'post_type'=>'post', 'post_status'=>$i % 4 ? 'publish' : 'draft',
        'post_title'=>($i % 5 ? 'Article ' : 'Travel ').$i,
    ]);
}
// Generate a real WP_Query search, replacing only the database results.
add_filter('posts_pre_query', static function($result, $query) use ($posts) {
    if (!$query->get('bench_search')) return $result;
    if (!str_contains($GLOBALS["wpdb"]->remove_placeholder_escape($query->request), "LIKE '%Travel%'")) {
        throw new RuntimeException('Search predicate missing');
    }
    return wp_list_pluck(array_slice(array_values(array_filter($posts, static fn($post) =>
        $post->post_status === 'publish' && str_contains($post->post_title, $query->get('s'))
    )), 0, 10), 'ID');
}, 10, 2);
measure_feature('Search', 40, static function() {
    $query = new WP_Query(['fields'=>'ids','s'=>'Travel', 'bench_search'=>true, 'post_type'=>'post',
        'post_status'=>'publish', 'no_found_rows'=>true, 'cache_results'=>false,
        'update_post_term_cache'=>false, 'update_post_meta_cache'=>false]);
    return $query->posts;
}, fn($ids) => $ids === [5,10,15,25,30,35,45,50,55,65]);

add_action('rest_api_init', static function() use ($posts) {
    register_rest_route('bench/v1', '/posts', [
        'methods'=>'GET', 'permission_callback'=>'__return_true',
        'callback'=>static fn($request) => wp_list_pluck(array_slice($posts, 0, $request['limit']), 'ID'),
    ]);
});
rest_get_server();
measure_feature('REST', 100, static function() {
    $request = new WP_REST_Request('GET', '/bench/v1/posts');
    $request->set_param('limit', 20);
    $response = rest_do_request($request);
    return wp_json_encode($response->get_data());
}, fn($json) => json_decode($json) === range(1,20));

measure_feature('ObjectCache', 100, static function($i) {
    $key = 'article-'.$i;
    wp_cache_set($key, 'published', 'bench');
    $value = wp_cache_get($key, 'bench');
    wp_cache_delete($key, 'bench');
    return [$value, wp_cache_get($key, 'bench')];
}, fn($row) => $row === ['published', false]);

echo json_encode(['version'=>PHP_VERSION, 'wp'=>$wp_version, 'boot'=>$boot,
    'features'=>$features, 'peak'=>memory_get_peak_usage(true)], JSON_THROW_ON_ERROR);
