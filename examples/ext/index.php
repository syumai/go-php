<?php
if (demo_answer() !== 42 || demo_join("A\0", "\xff") !== "A\0\xff") {
    throw new RuntimeException('Unexpected extension result');
}
echo demo_join('Hello, ', 'PHP!'), PHP_EOL;
