
export const COURSES = [
  'sql-mastery',
  'production-debugging',
  'git',
  'linux',
  'fast-kubernetes',
  'java-mastery',
  'interview-prep-45',
  'engineering-playbook',
  'docker',
  'advanced-python-interview',
  '100-days-of-devops',
] as const;

export const SQL_LESSON = { course: 'sql-mastery', id: '2cad97e4-5913-5521-a963-b8500d72e23c' } as const;

export const COUNTED_PATHS = ['neetcode-150', 'blind-75', 'grind-169', 'leetcode-150-roadmap'] as const;

export const PUBLIC_LESSON = { course: 'engineering-playbook', name: /jwt/i } as const;

export const LEARNER_SECTIONS = ['/learning', '/learning/subjects', '/diary', '/paths', '/captures', '/labs'] as const;

export const LEGAL_PAGES = [
  'terms',
  'privacy',
  'refund-policy',
  'grievance',
  'security',
  'cookies',
  'acceptable-use',
  'dpa',
] as const;

export const TEST_MARK = 'QA-TEST';

export const NAMED_ADMIN_PAGES = [
  '/users',
  '/admin/rbac/roles',
  '/admin/rbac/permissions',
  '/admin/content-reports',
  '/admin/coupons',
  '/admin/regional-pricing',
  '/admin/labs/usage',
  '/teach/code-similarity',
] as const;

export const LEARNING_VIEWS = ['/learning/subjects', '/learning/mistakes', '/learning/recap', '/learning/highlights'] as const;

export const ORG_ONLY_PAGES = ['/users', '/admin/rbac/roles', '/org/settings', '/org/reports', '/courses/docker/edit'] as const;

export const GATED_FEATURES = ['captures', 'interview-prep', 'interview-exp', 'wiki'] as const;

export const ENROLMENT_TABS = ['revision', 'faq', 'reviews', 'final-test'] as const;
