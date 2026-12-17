export interface UserProfile {
  id: string;
  name: string;
  email?: string;
  avatarUrl?: string;
  customAvatarId?: string;
  isGuest?: boolean;
  role: string;
  level: number;
  avatarColor: string;
  bio: string;
  completedLevelIds: string[];
  totalXp: number;
  unlockedSolutionLessonIds: string[];
  lastActiveExercise: string;
  streakDays: number;
  longestStreak?: number;
  lastActivityDate?: string;
  badges?: string[];
}

export const GUEST_USER: UserProfile = {
  id: 'guest',
  name: 'Guest Learner',
  isGuest: true,
  role: 'BEAM Newcomer',
  level: 1,
  avatarColor: '#64748B',
  bio: 'Exploring Erlang & OTP on the interactive BEAM platform.',
  completedLevelIds: [],
  totalXp: 0,
  unlockedSolutionLessonIds: [],
  lastActiveExercise: 'ch01-l01',
  streakDays: 0,
  longestStreak: 0,
};

/**
 * Single Canonical Source of Truth for XP, Level (1-7), and Role titles across BeamForge.
 */
export function xpToRole(xp: number): { level: number; role: string } {
  if (xp < 300) return { level: 1, role: 'BEAM Newcomer' };
  if (xp < 700) return { level: 2, role: 'Pattern Matcher' };
  if (xp < 1200) return { level: 3, role: 'OTP Apprentice' };
  if (xp < 2000) return { level: 4, role: 'Concurrency Artisan' };
  if (xp < 3000) return { level: 5, role: 'Fault Tolerance Engineer' };
  if (xp < 4500) return { level: 6, role: 'OTP Architect' };
  return { level: 7, role: 'BEAM Grandmaster' };
}

export const DEFAULT_USERS: Record<string, UserProfile> = {
  user_alpha: {
    id: 'user_alpha',
    name: 'Alpha Tester',
    role: 'BEAM Newcomer',
    level: 1,
    avatarColor: '#3B82F6', // Blue
    bio: 'Fresh recruit tackling Erlang functional syntax and immutable pattern matching.',
    completedLevelIds: [],
    totalXp: 0,
    unlockedSolutionLessonIds: [],
    lastActiveExercise: 'ch01-l01',
    streakDays: 0,
    longestStreak: 0,
  },
  user_beta: {
    id: 'user_beta',
    name: 'Beta Learner',
    role: 'Concurrency Artisan',
    level: 4,
    avatarColor: '#8B5CF6', // Purple
    bio: 'Intermediate developer implementing supervision trees, link/monitor traps, and gen_servers.',
    completedLevelIds: [
      'ch01-l01', 'ch01-l02', 'ch01-l03', 'ch01-l04', 'ch01-l05', 'ch01-l06', 'ch01-l07', 'ch01-l08',
      'ch02-l01', 'ch02-l02', 'ch02-l03', 'ch02-l04', 'ch02-l05', 'ch02-l06', 'ch02-l07', 'ch02-l08',
      'ch03-l01', 'ch03-l02', 'ch03-l03', 'ch03-l04', 'ch03-l05', 'ch03-l06', 'ch03-l07',
      'ch04-l01', 'ch04-l02', 'ch04-l03', 'ch04-l04', 'ch04-l05', 'ch04-l06', 'ch04-l07', 'ch04-l08',
      'ch05-l01', 'ch05-l02', 'ch05-l03', 'ch05-l04', 'ch05-l05', 'ch05-l06', 'ch05-l07',
    ],
    totalXp: 1450,
    unlockedSolutionLessonIds: ['ch02-l08'],
    lastActiveExercise: 'ch06-l01',
    streakDays: 4,
    longestStreak: 4,
  },
  user_master: {
    id: 'user_master',
    name: 'BEAM Master',
    role: 'BEAM Grandmaster',
    level: 7,
    avatarColor: '#10B981', // Emerald
    bio: 'Senior systems engineer building distributed XMPP RFC 6120 clusters with zero downtime.',
    completedLevelIds: [
      // Chapters 1 to 11 full completion
      'ch01-l01', 'ch01-l02', 'ch01-l03', 'ch01-l04', 'ch01-l05', 'ch01-l06', 'ch01-l07', 'ch01-l08',
      'ch02-l01', 'ch02-l02', 'ch02-l03', 'ch02-l04', 'ch02-l05', 'ch02-l06', 'ch02-l07', 'ch02-l08',
      'ch03-l01', 'ch03-l02', 'ch03-l03', 'ch03-l04', 'ch03-l05', 'ch03-l06', 'ch03-l07',
      'ch04-l01', 'ch04-l02', 'ch04-l03', 'ch04-l04', 'ch04-l05', 'ch04-l06', 'ch04-l07', 'ch04-l08',
      'ch05-l01', 'ch05-l02', 'ch05-l03', 'ch05-l04', 'ch05-l05', 'ch05-l06', 'ch05-l07',
      'ch06-l01', 'ch06-l02', 'ch06-l03', 'ch06-l04', 'ch06-l05', 'ch06-l06', 'ch06-l07', 'ch06-l08', 'ch06-l09', 'ch06-l10',
      'ch07-l01', 'ch07-l02', 'ch07-l03', 'ch07-l04', 'ch07-l05', 'ch07-l06', 'ch07-l07', 'ch07-l08',
      'ch08-l01', 'ch08-l02', 'ch08-l03', 'ch08-l04', 'ch08-l05', 'ch08-l06', 'ch08-l07',
      'ch09-l01', 'ch09-l02', 'ch09-l03', 'ch09-l04', 'ch09-l05', 'ch09-l06', 'ch09-l07', 'ch09-l08',
      'ch10-l01', 'ch10-l02', 'ch10-l03', 'ch10-l04', 'ch10-l05', 'ch10-l06', 'ch10-l07',
      'ch11-l01', 'ch11-l02', 'ch11-l03', 'ch11-l04', 'ch11-l05', 'ch11-l06', 'ch11-l07', 'ch11-l08',
      'ch12-m1', 'ch12-m2', 'ch12-m3', 'ch12-m4', 'ch12-m5', 'ch12-m6',
    ],
    totalXp: 5200,
    unlockedSolutionLessonIds: ['ch06-l10', 'ch09-l08'],
    lastActiveExercise: 'ch12-m4',
    streakDays: 14,
    longestStreak: 14,
  },
};

