import { useState } from "react";
import Icon from "../../common/Icon";
import GoogleLoginButton from "./components/GoogleLoginButton";
import { twMerge } from "tailwind-merge";

export default function AuthPage() {
  const [form, setForm] = useState({
    name: "",
    email: "",
    password: "",
    confirmpassword: "",
  });
  const [showpassword, setshowpassword] = useState<boolean>(false);
  const [isSignUp, setIsSignUp] = useState<boolean>(false);
  const [loading, setLoading] = useState<boolean>(false);

  function switchmode() {
    setIsSignUp(!isSignUp);
    setForm({ name: "", email: "", password: "", confirmpassword: "" });
  }

  return (
    <main className="flex justify-center mb-20">
      <div className="flex flex-col gap-8">
        <div className="flex flex-col items-center gap-2 text-center">
          <h1>Welcome</h1>
          <h2>Log In to Continue Your Job Journey</h2>
        </div>
        <div className="gradient-border shadow-lg">
         <div className="flex flex-col gap-4 bg-white rounded-2xl p-10">
          <form className="flex flex-col gap-8">
            {isSignUp && (
                <div className="flex flex-col gap-2 w-full">
              <span className="text-gray-600 text-sm">Name</span>
              <input
                type="text"
                name="name"
                required={true}
                minLength={3}
                value={form.name}
                onChange={(e) =>
                    setForm({ ...form, [e.target.name]: e.target.value })
                }
                placeholder="John Doe"
                className="py-4 px-6 placeholder:text-gray-400 rounded-lg outline-none border-none font-medium"
                />
            </div>
            )}
            <div className="flex flex-col gap-2 w-full">
              <span className="text-gray-600 text-sm">Email Address</span>
              <input
                type="email"
                name="email"
                required={true}
                minLength={3}
                value={form.email}
                onChange={(e) =>
                    setForm({ ...form, [e.target.name]: e.target.value })
                }
                placeholder="johndoe@gmail.com"
                className="py-4 px-6 placeholder:text-gray-400 rounded-lg outline-none border-none font-medium"
                />
            </div>
            <div className="flex flex-col gap-2 w-full">
              <span className="text-gray-600 text-sm">Password</span>
              <div className="relative w-full">
                <input
                  type={showpassword ? "text" : "password"}
                  name="password"
                  required={true}
                  minLength={8}
                  value={form.password}
                  onChange={(e) =>
                    setForm({ ...form, [e.target.name]: e.target.value })
                }
                placeholder="••••••••••"
                className="py-4 pl-6 pr-12 placeholder:text-gray-400 rounded-lg outline-none border-none font-medium"
                />
                <button
                  type="button"
                  onClick={() => setshowpassword(!showpassword)}
                  disabled={!form.password.length}
                  className="absolute inset-y-0 right-4 my-auto flex items-center cursor-pointer disabled:pointer-events-none disabled:opacity-50"
                  >
                  <Icon
                    icon={showpassword ? "visibilityOff" : "visibility"}
                    className="text-gray-400 text-2xl"
                  />
                </button>
              </div>
            </div>

            <button type="submit" disabled={loading} className="auth-button hover:primary-gradient-hover disabled:cursor-not-allowed disabled:animate-pulse">
                <p>{loading ? "Signing you in...":"Continue"}</p>
            </button>

          </form>
           <figure className="flex justify-center items-center gap-x-2 my-4">
              <div className="h-[0.05rem] w-full bg-gray-300" />
              <p className="font-inter text-gray-400 text-xs font-medium">
                OR
              </p>
              <div className="h-[0.05rem] w-full bg-gray-300" />
            </figure>
             <GoogleLoginButton
              className={twMerge(
                "flex items-center justify-center gap-x-4 bg-white duration-300 py-3 px-8 rounded-3xl cursor-pointer outline-none w-full text-black font-medium border-2 border-gray-300 disabled:cursor-not-allowed disabled:animate-pulse"
              )}
            >
              <img src="/images/google.svg" alt="google logo" className="h-6" />
              Continue with Google
            </GoogleLoginButton>
            <div className="flex justify-center items-center">
              <button
                className=" px-4 py-2 font-medium text-base text-back rounded-xl cursor-pointer  outline-none border-none"
                onClick={switchmode}
              >
                {isSignUp ? (
                  <p>
                    Already have an account?{" "}
                    <span className="text-primary">Sign In</span>
                  </p>
                ) : (
                  <p>
                    Dont't have an account?{" "}
                    <span className="text-primary">Sign Up</span>
                  </p>
                )}
              </button>
            </div>
            </div>   
        </div>
      </div>
    </main>
  );
}
