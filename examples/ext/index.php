<?php
if (!extension_loaded('demo') || phpversion('demo') !== '1.0' ||
    (new ReflectionFunction('demo_join'))->getExtensionName() !== 'demo' ||
    (new ReflectionClass('Demo'))->getExtensionName() !== 'demo' ||
    DEMO_ANSWER !== 42 || Demo::scale(2.25, true) !== 4.5 || Demo::scale(3) !== 3.0) {
    throw new RuntimeException('Zend registration failed');
}
if (demo_answer() !== 42 || demo_join("A\0", "\xff") !== "A\0\xff") {
    throw new RuntimeException('Unexpected extension result');
}
$total = 5;
$values = [10, 20, 30];
unset($values[1]);
if (demo_total($values, $total) !== 2 || $total !== 45 ||
    demo_total(['first' => -4, 8 => 1], $total) !== 2 || $total !== 42 ||
    demo_lookup(["a\0b" => "x\0y"], "a\0b") !== "x\0y" ||
    demo_lookup([], 'missing') !== null ||
    demo_length(str_repeat("A\0", 65536)) !== 131072) {
    throw new RuntimeException('Guest memory access failed');
}
echo demo_join('Hello, ', 'PHP!'), PHP_EOL;
