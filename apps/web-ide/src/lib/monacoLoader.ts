'use client';

import { loader } from '@monaco-editor/react';

// Serve Monaco from our own origin (copied to /public/monaco by scripts/copy-monaco.mjs)
// instead of the default CDN, so the editor works offline, behind firewalls and under a strict CSP.
loader.config({ paths: { vs: '/monaco/vs' } });
