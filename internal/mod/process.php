<?php
namespace Symfony\Component\Process;

// WASI has no shell. Report no executable to Symfony's executable probe.
function exec($command) { return false; }
