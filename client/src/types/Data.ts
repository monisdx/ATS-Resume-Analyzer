export interface User {
  _id: string;
  name: string;
  email: string;
  password?: string;
  isadmin: boolean;
  picture?: string;
  problems: string[];
}

export interface Problem {
  _id: string;
  title: string;
  description: string;
  difficulty: string;
  inputformat: string;
  outputformat: string;
  constraints: string;
  exampleinput: string;
  exampleoutput: string;
  testcases: Testcase[];
}

export interface Testcase {
  input: string;
  expectedoutput: string;
}

export interface Testresult {
  testcase: number;
  status: boolean;
}

export interface Filter {
  keyword?: string;
  difficulty?: string;
}

export interface Submission {
  _id: string;
  user_id: string;
  problem_id: Problem;
  language: string;
  message: string;
  status: boolean;
  createdAt: Date;
}

export interface Job {
  title: string;
  description: string;
  location: string;
  requiredSkills: string[];
}

export interface Feature {
  id: string;
  title: string;
  text: string;
  imgPath: string;
  bg_color: string;
  color: string;
}

export interface Resume {
  id: string;
  companyName?: string;
  jobTitle?: string;
  imagePath: string;
  resumePath: string;
  feedback: Feedback;
}

export interface Feedback {
  overallScore: number;
  ATS: {
    score: number;
    tips: {
      type: "good" | "improve";
      tip: string;
    }[];
  };
  toneAndStyle: {
    score: number;
    tips: {
      type: "good" | "improve";
      tip: string;
      explanation: string;
    }[];
  };
  content: {
    score: number;
    tips: {
      type: "good" | "improve";
      tip: string;
      explanation: string;
    }[];
  };
  structure: {
    score: number;
    tips: {
      type: "good" | "improve";
      tip: string;
      explanation: string;
    }[];
  };
  skills: {
    score: number;
    tips: {
      type: "good" | "improve";
      tip: string;
      explanation: string;
    }[];
  };
}