import { expect, test } from 'vitest'
import { indentOf } from '../indentOf'
import { languageOf } from '../languageNames'
import { loadLanguage } from '../loadLanguage'

test.each([
  ['/etc/nginx/nginx.conf', 'nginx'],
  ['/etc/nginx/conf.d/shop.conf', 'nginx'],
  ['/etc/nginx/sites-available/default', 'nginx'],
  ['/srv/config/nginx.prod.conf', 'nginx'],
  ['/etc/mysql/my.cnf', 'properties'],
  ['/etc/redis/redis.conf', 'properties'],
  ['/srv/.env', 'properties'],
  ['/srv/.env.local', 'properties'],
  ['/etc/systemd/system/web.service', 'properties'],
  ['/srv/Dockerfile', 'dockerfile'],
  ['/srv/Dockerfile.dev', 'dockerfile'],
  ['/home/a/.bashrc', 'shell'],
  ['/etc/profile', 'shell'],
  ['/srv/deploy.sh', 'shell'],
  ['/srv/compose.YAML', 'yaml'],
  ['/srv/package.json', 'json'],
  ['/srv/Cargo.toml', 'toml'],
  ['/srv/app.py', 'python'],
  ['/srv/app.mjs', 'javascript'],
  ['/srv/app.tsx', 'typescript'],
  ['/srv/index.html', 'html'],
  ['/srv/a.css', 'css'],
  ['/srv/index.php', 'php'],
  ['/srv/main.go', 'go'],
  ['/srv/dump.sql', 'sql'],
  ['/srv/README.md', 'markdown'],
  ['/srv/notes.txt', null],
])('%s is %s', (path, language) => {
  expect(languageOf(path, '')).toBe(language)
})

test.each([
  ['#!/bin/bash -e', 'shell'],
  ['#!/usr/bin/env python3', 'python'],
  ['#!/usr/bin/env node', 'javascript'],
  ['#!/usr/bin/php', 'php'],
  ['#!/usr/bin/perl', null],
  ['just text about bash', null],
])('a script that starts with %s is %s', (firstLine, language) => {
  expect(languageOf('/usr/local/bin/deploy', firstLine)).toBe(language)
})

test.each([
  'css',
  'dockerfile',
  'go',
  'html',
  'javascript',
  'json',
  'markdown',
  'nginx',
  'php',
  'properties',
  'python',
  'shell',
  'sql',
  'toml',
  'typescript',
  'yaml',
] as const)('there are colours for %s', async (name) => {
  expect(await loadLanguage(name)).toBeTruthy()
})

test.each([
  [['a:', '  b: 1'], '  '],
  [['server {', '    listen 80;', '}'], '    '],
  [['all:', '\tgo build'], '\t'],
  [['no indent'], '  '],
  [[' * a comment', '    code'], '    '],
])('takes the indentation of %j', (lines, indent) => {
  expect(indentOf(lines)).toBe(indent)
})
