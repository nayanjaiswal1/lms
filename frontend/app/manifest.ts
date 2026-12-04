import type { MetadataRoute } from 'next'

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: 'MindForge',
    short_name: 'MindForge',
    description: 'AI-powered learning platform — forge your knowledge end to end.',
    start_url: '/',
    scope: '/',

    display: 'standalone',
    display_override: ['window-controls-overlay', 'standalone', 'browser'],

    orientation: 'portrait-primary',

    background_color: '#FAFAF7',
    theme_color: '#231D1A',

    categories: ['education', 'productivity'],

    icons: [
      {
        src: '/icons/icon-192.png',
        sizes: '192x192',
        type: 'image/png',
        purpose: 'any',
      },
      {
        src: '/icons/icon-192-maskable.png',
        sizes: '192x192',
        type: 'image/png',
        purpose: 'maskable',
      },
      {
        src: '/icons/icon-512.png',
        sizes: '512x512',
        type: 'image/png',
        purpose: 'any',
      },
      {
        src: '/icons/icon-512-maskable.png',
        sizes: '512x512',
        type: 'image/png',
        purpose: 'maskable',
      },
    ],

    shortcuts: [
      {
        name: 'Dashboard',
        short_name: 'Home',
        description: 'Your learning progress and streaks',
        url: '/dashboard',
        icons: [{ src: '/icons/shortcuts/dashboard.png', sizes: '96x96' }],
      },
      {
        name: 'My Learning',
        short_name: 'Learn',
        description: 'Continue your current curriculum',
        url: '/learn',
        icons: [{ src: '/icons/shortcuts/learn.png', sizes: '96x96' }],
      },
      {
        name: 'Practice Cards',
        short_name: 'Practice',
        description: 'Spaced repetition review session',
        url: '/practice',
        icons: [{ src: '/icons/shortcuts/practice.png', sizes: '96x96' }],
      },
      {
        name: 'Quick Quiz',
        short_name: 'Quiz',
        description: 'Test your knowledge',
        url: '/quiz',
        icons: [{ src: '/icons/shortcuts/quiz.png', sizes: '96x96' }],
      },
    ],

  }
}
