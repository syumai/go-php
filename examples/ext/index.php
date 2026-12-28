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
echo demo_join('Hello, ', 'PHP!'), PHP_EOL;
