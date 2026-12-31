import { features, resumes } from "../../constants";
import ResumeCard from "./components/ResumeCard";
import FeatureCard from "./components/FeatureCard";

export default function HomePage() {
  return (
    <section className="main-section">
      <div className="page-heading py-16">
        <h1>Track Your Applications & Resume Ratings</h1>
        <h2>Review your submissions and check AI-powered feedback.</h2>
      </div>
      
      <div className="resumes-section">
        {resumes.map((resume) => (
            <ResumeCard key={resume.id} resume={resume} />
        ))}
      </div>

       <div className="page-heading py-16">
        <h1>Everything you need to land more interviews</h1>
        <h2>Our AI-powered platform provides deep insights into your resume, helping you tailor it perfectly to any job description.</h2>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {features.map((feature)=>(
          <FeatureCard key={feature.id} feature={feature}/>
        ))}
      </div>

    </section>
  )
}
