export const FEATURES = {
  SOCIAL_AUTH:       'social_auth',
  MAGIC_LINK:        'magic_link',

  CODING_PROBLEMS:   'coding_problems',
  QUIZZES:           'quizzes',
  ASSESSMENTS:       'assessments',
  FLASHCARDS:        'flashcards',
  CERTIFICATES:      'certificates',
  AI_FEATURES:       'ai_features',

  MENTORS:           'mentors',
  WIKI:              'wiki',
  KNOWLEDGE_MEMORY:  'knowledge_memory',

  SYSTEM_DESIGN:     'system_design',
  INTERVIEW_BOARD:   'interview_board',
  LOAD_TEST:         'load_test',
  PATH_TRACKER:      'path_tracker',
  CAPTURES:          'captures',
  INTERVIEW_EXP:     'interview_exp',
  INTERVIEW_PREP:    'interview_prep',

  PAYMENTS:          'payments',
  ANONYMOUS_TESTS:   'anonymous_tests',
  MULTI_ORG:         'multi_org',
  PROFILE:           'profile',

  COURSES:           'courses',
  PRACTICE_AI:       'practice_ai',
  BATCH_CHAT:        'batch_chat',

  WHAT_NOW:          'what_now',

  REVISION_DIGEST:   'revision_digest',

  GITLAB_INTEGRATION: 'gitlab_integration',

  AI_CONNECTOR: 'ai_connector',

  SESSION_BOOKING: 'session_booking',

  LESSON_COMPILER_BOTTOM_DOCK: 'lesson_compiler_bottom_dock',

  PATH_LIST_VIEW: 'path_list_view',

  NOTEBOOK_TIMELINE: 'notebook_timeline',

  MULTI_ACCOUNT: 'multi_account',

  ROLE_SWITCH: 'role_switch',
} as const;

export type Feature = (typeof FEATURES)[keyof typeof FEATURES];

export const INTERFACE_OPTIONS: ReadonlySet<Feature> = new Set<Feature>([
  FEATURES.LESSON_COMPILER_BOTTOM_DOCK,
  FEATURES.PATH_LIST_VIEW,
  FEATURES.NOTEBOOK_TIMELINE,
  FEATURES.MULTI_ACCOUNT,
  FEATURES.ROLE_SWITCH,
]);

type UnlockVia = 'plan' | 'addon' | 'plan_or_addon';

export interface LockedFeatureInfo {
  unlock_via:    UnlockVia;
  cta_label:     string;
  reason:        string;
}

export const FEATURE_META: Record<Feature, { label: string; description: string }> = {
  social_auth:      { label: 'Social Login',       description: 'Sign in with Google, GitHub, or Microsoft' },
  magic_link:       { label: 'Magic Link',          description: 'Passwordless email login' },
  coding_problems:  { label: 'Coding Problems',     description: 'In-browser coding challenges with test cases' },
  quizzes:          { label: 'Quizzes',             description: 'AI-generated module quizzes' },
  assessments:      { label: 'Assessments',         description: 'Proctored MCQ & coding tests with auto-grading and analytics' },
  flashcards:       { label: 'Flashcards',          description: 'Spaced repetition review cards' },
  certificates:     { label: 'Certificates',        description: 'Verifiable completion certificates' },
  ai_features:      { label: 'AI Features',         description: 'AI-generated curriculum, quizzes, and revision plans' },
  mentors:          { label: 'Mentors',             description: 'Mentor assignment and chat' },
  knowledge_memory: { label: 'Knowledge Memory',  description: 'Per-point learning memory: what the student knows, due reviews and the AI connector session plan' },
  wiki:             { label: 'Wiki',                description: 'Collaborative org knowledge base' },
  system_design:    { label: 'System Design',       description: 'Drag-and-drop architecture canvas' },
  interview_board:  { label: 'Interview Board',     description: 'Live coding interviews with real-time shared editor' },
  load_test:        { label: 'Load Test Simulator', description: 'Real HTTP load testing and canvas traffic simulation' },
  captures:         { label: 'Captures',            description: 'Screenshots, PDFs and links inbox, sorted into the journal or flashcards' },
  path_tracker:     { label: 'Paths',               description: 'Problem lists and AI roadmaps with notes, spaced revision and overlap view' },
  interview_exp:    { label: 'Interview experiences', description: 'Crowd-sourced company/position interview Q&A with voting and nested discussion' },
  interview_prep:   { label: 'Interview prep',     description: 'Mock interview plans with AI-graded conceptual, behavioral and coding rounds' },
  payments:         { label: 'Payments',            description: 'Paid course enrollment via Stripe / Razorpay' },
  anonymous_tests:  { label: 'Anonymous Tests',     description: 'Public tests with no login required' },
  multi_org:        { label: 'Multiple organizations', description: 'Belong to and switch between multiple organizations' },
  profile:          { label: 'Learning Profile',    description: 'Public learning identity with skills, achievements, and statistics' },
  courses:          { label: 'Courses',             description: 'Video, PDF, and notes-based course content with progress tracking' },
  practice_ai:      { label: 'AI Interview Prep',  description: 'AI-generated interview questions with personalised feedback' },
  batch_chat:       { label: 'Group Chat',          description: 'Mentor–student messaging within groups' },
  what_now:         { label: 'What Now?',           description: 'A single-question room for deciding what to work on next' },
  revision_digest:  { label: 'Daily Learning Recap', description: 'Every evening: a recall question, what you learned, your recurring mistake and tomorrow\'s plan, emailed once a day' },
  gitlab_integration: { label: 'GitLab Integration', description: 'Connect your GitLab account and your organization\'s GitLab instance' },
  ai_connector:     { label: 'AI Connector',        description: 'Connect your own Claude or ChatGPT to read lessons, save notes, and manage your calendar via MCP' },
  session_booking:  { label: 'Session booking',     description: 'Book 1:1 and group mentor sessions against published availability, with session credits and cancellation rules' },
  lesson_compiler_bottom_dock: { label: 'Code runner at the bottom', description: 'Allow the lesson scratch compiler to dock to the bottom of the screen, not just the right side' },
  path_list_view:   { label: 'Path split view',     description: 'The list view of a path (split view with notes). Off by default: paths open in the table view' },
  notebook_timeline: { label: 'Notebook timeline', description: 'The Timeline view of the notebook: notes and finished tasks as cards by day, with category chips and merge. Off by default: the notebook shows Questions and By day' },
  role_switch:      { label: 'Role switching',     description: 'Members with several roles pick one to act as; they then get only that role\'s permissions until they switch back to all roles. Off by default' },
  multi_account:    { label: 'Multiple Accounts',   description: 'Stay signed in to several accounts in one browser. Each account is added by signing in to it, and anyone using that browser can switch between them until they sign out' },
};
