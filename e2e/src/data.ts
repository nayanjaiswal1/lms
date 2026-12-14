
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

export const COUNTED_PATHS = [
  { slug: 'neetcode-150', count: 150 },
  { slug: 'blind-75', count: 75 },
  { slug: 'grind-169', count: 169 },
  { slug: 'leetcode-150-roadmap', count: 150 },
] as const;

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
