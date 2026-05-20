export type User = {
  id: string;
  email: string;
  username: string;
  points: number;
  created_at: string;
};

export type Difficulty = 'beginner' | 'intermediate' | 'advanced';
export type LabStatus = 'not_started' | 'in_progress' | 'solved';

export type Lab = {
  id: string;
  title: string;
  category: string;
  difficulty: Difficulty;
  points: number;
  tags: string[];
  briefing: string;
  scenario: string;
  input_label: string;
  input_hint: string;
  hints: string[];
  writeup: string;
};

export type LabListItem = Lab & {
  status: LabStatus;
  hints_used: number;
  points_awarded: number;
};

export type LabDetail = Lab & {
  status: LabStatus;
  hints_used: number;
  hints_revealed: string[];
  points_awarded: number;
  writeup_visible: boolean;
};

export type SubmitResult = {
  success: boolean;
  feedback: string;
  points_awarded: number;
  first_solve: boolean;
};

export type DashboardStats = {
  points: number;
  rank: number;
  total_users: number;
  solved_count: number;
  in_progress_count: number;
  total_labs: number;
  percent_solved: number;
  attempts_total: number;
};

export type RecentActivity = {
  lab_id: string;
  lab_title: string;
  success: boolean;
  when: string;
};

export type Dashboard = {
  stats: DashboardStats;
  recent: RecentActivity[];
  next_labs: Lab[];
};

export type LeaderboardRow = {
  username: string;
  points: number;
  solved_count: number;
  rank: number;
};

export type TheoryItem = {
  slug: string;
  title: string;
  summary: string;
  tags: string[];
};

export type TheoryArticle = TheoryItem & { content: string };

export type Achievement = {
  id: string;
  user_id: string;
  code: string;
  title: string;
  description: string;
  icon: string;
  unlocked_at: string;
};
