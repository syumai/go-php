<?php

// Build a relocatable vendor tree. Never execute project or package code here.
declare(strict_types=1);

function save(string $file, string $data): void
{
    if (file_put_contents(__DIR__.'/vendor/'.$file, $data) !== strlen($data)) {
        throw new RuntimeException("Cannot create $file");
    }
}

function relative(string $path): string
{
    if (str_starts_with($path, '/') || str_contains($path, '\\') || in_array('..', explode('/', $path), true)) {
        throw new RuntimeException("Invalid package path: $path");
    }
    return implode('/', array_filter(explode('/', $path), fn ($s) => $s !== '' && $s !== '.'));
}

function versionAllowed(string $constraint, bool $ignoreUpper): bool
{
    foreach (preg_split('/\s*\|{1,2}\s*/', $constraint) as $part) {
        $part = preg_replace('/^(\d+(?:\.\d+)*) - (\d+(?:\.\d+)*)$/', '>=$1 <=$2', trim($part));
        $ok = true;
        foreach (preg_split('/[\s,]+/', $part) as $term) {
            if ($term === '*') {
                continue;
            }
            if (!preg_match('/^([~^]|>=?|<=?|!=|==?)?v?(\d+(?:\.\d+){0,2})(\.\*)?$/', $term, $m)) {
                throw new RuntimeException("Use --composer for PHP constraint $constraint");
            }
            $v = explode('.', $m[2]);
            $lower = implode('.', array_pad($v, 3, '0'));
            $i = match ($m[1]) {
                '^' => 0,
                '~' => count($v) === 3 ? 1 : 0,
                default => count($v) - 1,
            };
            $v[$i]++;
            $upper = implode('.', array_pad(array_slice($v, 0, $i + 1), 3, '0'));
            $ok = $ok && match ($m[1]) {
                '^', '~' => version_compare(PHP_VERSION, $lower, '>=') && ($ignoreUpper || version_compare(PHP_VERSION, $upper, '<')),
                '<', '<=' => $ignoreUpper || version_compare(PHP_VERSION, $m[1] === '<=' ? $upper : $lower, '<'),
                default => isset($m[3])
                    ? version_compare(PHP_VERSION, $lower, '>=') && ($ignoreUpper || version_compare(PHP_VERSION, $upper, '<'))
                    : version_compare(PHP_VERSION, $lower, $m[1] ?: '=='),
            };
        }
        if ($ok) {
            return true;
        }
    }
    return false;
}

// Tokenize classmap sources without including them. Skip anonymous classes
// and Foo::class constants.
function classes(string $file): Generator
{
    $ns = '';
    $prev = null;
    foreach (token_get_all(file_get_contents($file)) as $token) {
        [$id, $value] = is_array($token) ? $token : [$token, $token];
        if (in_array($id, [T_COMMENT, T_DOC_COMMENT, T_WHITESPACE], true)) {
            continue;
        }
        if ($prev === T_NAMESPACE) {
            $ns = $id === '{' ? '' : $value.'\\';
        }
        if ($id === T_STRING && in_array($prev, [T_CLASS, T_ENUM, T_INTERFACE, T_TRAIT], true)) {
            yield $ns.$value;
        }
        $prev = $id;
    }
}

function indexClasses(string $base, string $prefix, array $autoload, bool $optimize): array
{
    $map = [];
    $dirs = $autoload['classmap'] ?? [];
    if ($optimize) {
        foreach ($autoload['psr-4'] ?? [] as $paths) {
            foreach ((array)$paths as $path) {
                if (relative($path) !== '') {
                    $dirs[] = $path;
                }
            }
        }
    }
    foreach (array_unique($dirs) as $dir) {
        $dir = relative($dir);
        $path = $base.'/'.$dir;
        if (!file_exists($path)) {
            continue;
        }
        $files = is_dir($path)
            ? new RecursiveIteratorIterator(new RecursiveDirectoryIterator($path, FilesystemIterator::SKIP_DOTS))
            : [new SplFileInfo($path)];
        foreach ($files as $file) {
            if (!in_array($file->getExtension(), ['php','inc','hh'], true) || $file->isLink()) {
                continue;
            }
            $local = substr($file->getPathname(), strlen($base) + 1);
            foreach ($autoload['exclude-from-classmap'] ?? [] as $exclude) {
                if (str_contains('/'.$local, '/'.trim($exclude, '/').'/')) {
                    continue 2;
                }
            }
            foreach (classes($file->getPathname()) as $class) {
                $map[$class] ??= $prefix.$local;
            }
        }
    }
    return $map;
}

function pathCode(string $path): string
{
    return "__DIR__ . '/../..' . ".var_export('/'.rtrim($path, '/'), true);
}

function generate(array $args): void
{
    $app = json_decode(file_get_contents('/composer.json'), true, 512, JSON_THROW_ON_ERROR);
    $lock = json_decode(file_get_contents('/composer.lock'), true, 512, JSON_THROW_ON_ERROR);
    $keys = explode(' ', 'name version require require-dev conflict replace provide minimum-stability prefer-stable repositories extra');
    $inputs = array_intersect_key($app, array_flip($keys));
    foreach (['platform', 'policy'] as $key) {
        if (isset($app['config'][$key])) {
            $inputs['config'][$key] = $app['config'][$key];
        }
    }
    ksort($inputs);
    if (md5(json_encode($inputs, JSON_THROW_ON_ERROR)) !== ($lock['content-hash'] ?? null)) {
        throw new RuntimeException('composer.lock is stale. Run gphp mod tidy or use --composer.');
    }
    $dev = !in_array('--no-dev', $args, true);
    $devPackages = $dev ? ($lock['packages-dev'] ?? []) : [];
    $devNames = array_column($devPackages, 'name');
    $packages = array_column(array_merge($lock['packages'], $devPackages), null, 'name');
    $app['name'] ??= '__root__';
    $app['version'] ??= '1.0.0';
    if ($dev) {
        $app['require'] = ($app['require'] ?? []) + ($app['require-dev'] ?? []);
        $app['autoload'] = array_merge_recursive($app['autoload'] ?? [], $app['autoload-dev'] ?? []);
    }
    $provided = [];
    foreach ([$app, ...array_values($packages)] as $p) {
        $provided += ($p['provide'] ?? []) + ($p['replace'] ?? []);
    }
    $order = $seen = [];
    $visit = function ($name) use (&$visit, &$seen, &$order, $packages) {
        if (isset($seen[$name]) || !isset($packages[$name])) {
            return;
        }
        $seen[$name] = true;
        foreach ($packages[$name]['require'] ?? [] as $required => $_) {
            $visit($required);
        }
        $order[] = $name;
    };
    foreach (array_keys($packages) as $name) {
        $visit($name);
    }
    $order[] = $app['name'];
    $classmap = $files = $versions = $bins = $metadata = [];
    $psr = ['psr-4' => [], 'psr-0' => []];
    foreach ($order as $name) {
        $root = $name === $app['name'];
        $p = $root ? $app : $packages[$name];
        foreach ($p['require'] ?? [] as $key => $constraint) {
            if (in_array('--ignore-platform-req='.$key, $args, true) || isset($provided[$key])) {
                continue;
            }
            if (($key === 'php' && !versionAllowed($constraint, in_array('--ignore-platform-req=php+', $args, true)))
                || ($key === 'php-64bit' && PHP_INT_SIZE < 8)
                || (str_starts_with($key, 'ext-') && !extension_loaded(substr($key, 4)))
                || (str_contains($key, '/') && !isset($packages[$key]))) {
                throw new RuntimeException("$name requires $key $constraint");
            }
        }
        $prefix = $root ? '' : "vendor/$name/";
        $base = $root ? '' : __DIR__."/vendor/$name";
        $autoload = $p['autoload'] ?? [];
        $map = indexClasses($base, $prefix, $autoload, $root && ($app['config']['optimize-autoloader'] ?? false));
        $classmap = $map + $classmap;
        foreach (['psr-4','psr-0'] as $type) {
            foreach ($autoload[$type] ?? [] as $ns => $paths) {
                $dirs = array_map(fn ($path) => $prefix.relative($path), (array)$paths);
                $psr[$type][$ns] = array_merge($dirs, $psr[$type][$ns] ?? []);
            }
        }
        foreach ($autoload['files'] ?? [] as $path) {
            $files[md5($name.':'.$path)] = $prefix.relative($path);
        }
        $version = $p['version'];
        $v = [
            'pretty_version' => $version,
            'version' => preg_match('/^v?[0-9.]+$/', $version) ? implode('.', array_pad(explode('.', ltrim($version, 'v')), 4, '0')) : $version,
            'reference' => $p['dist']['reference'] ?? $p['source']['reference'] ?? null,
            'type' => $p['type'] ?? ($root ? 'project' : 'library'),
            'aliases' => [], 'dev_requirement' => in_array($name, $devNames, true),
        ];
        if ($root) {
            $rootInfo = $v + ['name' => $name, 'dev' => $dev];
        } else {
            $p['install-path'] = '../'.$name;
            $p['version_normalized'] = $v['version'];
            $metadata[] = $p;
            foreach ((array)($p['bin'] ?? []) as $bin) {
                $target = relative($bin);
                $alias = basename($target);
                if ($alias === '' || isset($bins[$alias]) || !is_file($base.'/'.$target)) {
                    continue;
                }
                $bins[$alias] = true;
                if (!is_dir(__DIR__.'/vendor/bin')) {
                    mkdir(__DIR__.'/vendor/bin');
                }
                save("bin/$alias", "#!/usr/bin/env php\n<?php\n".
                    "\$GLOBALS['_composer_autoload_path'] = __DIR__.'/../autoload.php';\n".
                    "\$GLOBALS['_composer_bin_dir'] = __DIR__;\n".
                    "require __DIR__.".var_export("/../$name/$target", true).";\n");
            }
        }
        $versions[$name] = $v;
        foreach (['provide' => 'provided','replace' => 'replaced'] as $field => $type) {
            foreach ($p[$field] ?? [] as $alias => $range) {
                if (str_contains($alias, '/')) {
                    $versions[$alias][$type][] = $range === 'self.version' ? $version : $range;
                }
            }
        }
    }
    $info = ['root' => $rootInfo,'versions' => $versions];
    $installed = "<?php\n\$data = ".var_export($info, true).";\n". <<<'CODE'
$data['root']['install_path'] = dirname(__DIR__, 2);
foreach ($data['versions'] as $name => &$v) {
    if (isset($v['type']) && $v['type'] !== 'metapackage') {
        $v['install_path'] = $name === $data['root']['name'] ? dirname(__DIR__,2) : dirname(__DIR__).'/'.$name;
    }
}
unset($v);
return $data;
CODE;
    save('composer/installed.php', $installed);
    save('composer/installed.json', json_encode(['packages' => $metadata,'dev' => $dev,'dev-package-names' => $devNames], JSON_THROW_ON_ERROR | JSON_UNESCAPED_SLASHES));
    $classmap['Composer\\InstalledVersions'] = 'vendor/composer/InstalledVersions.php';
    foreach (['classmap' => $classmap, 'psr4' => $psr['psr-4'], 'namespaces' => $psr['psr-0'], 'files' => $files] as $kind => $entries) {
        $code = "<?php\nreturn [\n";
        foreach ($entries as $key => $path) {
            $code .= var_export($key, true).' => '.(is_array($path)
                ? '['.implode(', ', array_map('pathCode', $path)).']' : pathCode($path)).",\n";
        }
        save("composer/autoload_$kind.php", $code."];\n");
    }
    save('autoload.php', <<<'CODE'
<?php
return (static function () {
    if (isset($GLOBALS['gphp_loaders'][__DIR__])) return $GLOBALS['gphp_loaders'][__DIR__];
    if (!class_exists(Composer\Autoload\ClassLoader::class, false)) require __DIR__.'/composer/ClassLoader.php';
    $loader = new Composer\Autoload\ClassLoader(__DIR__);
    $loader->addClassMap(require __DIR__.'/composer/autoload_classmap.php');
    foreach (require __DIR__.'/composer/autoload_psr4.php' as $prefix=>$dirs) $loader->setPsr4($prefix,$dirs);
    foreach (require __DIR__.'/composer/autoload_namespaces.php' as $prefix=>$dirs) $loader->set($prefix,$dirs);
    $loader->register(true);
    $GLOBALS['gphp_loaders'][__DIR__] = $loader;
    foreach (require __DIR__.'/composer/autoload_files.php' as $id=>$path) {
        if (empty($GLOBALS['__composer_autoload_files'][$id])) {
            $GLOBALS['__composer_autoload_files'][$id] = true;
            (static function ($file) { require $file; })($path);
        }
    }
    return $loader;
})();
CODE);
}

try {
    generate($argv);
} catch (Throwable $e) {
    fwrite(STDERR, $e->getMessage()."\n");
    exit(1);
}
