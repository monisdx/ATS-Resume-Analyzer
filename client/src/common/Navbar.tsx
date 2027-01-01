import { useState } from "react";
import { Link } from "react-router";
import { navLinks } from "../constants";
import Icon from "./Icon";

const Navbar = () => {
  const [mobileNav, setMobileNav] = useState<boolean>(false);

  return (
    <nav className="navbar">
      <Link to="/">
        <p className="text-2xl font-bold text-gradient">RESUMIND</p>
      </Link>
      <div className="flex max-md:hidden justify-center items-center gap-x-10">
        {navLinks.map((item, key) => (
          <Link
            to={item.to}
            key={key}
            className="text-md font-medium text-dark-200 hover:text-black"
          >
            {item.title}
          </Link>
        ))}
      </div>
      <Link to="/auth" className="primary-button hover:primary-gradient-hover w-fit max-md:hidden">
        Sign In
      </Link>

      {/* mobile nav */}
      <div className="hidden max-md:flex flex-1 justify-end items-center z-999">
        <button className="relative cursor-pointer" onClick={() => setMobileNav(!mobileNav)}>
          <Icon
            icon={mobileNav ? "close" : "menu"}
            className="text-[1.8rem] text-back"
          />
        </button>
        <div
          className={`${mobileNav ? "flex" : "hidden"} p-6 bg-white absolute top-25 right-0 mx-4 my-2 min-w-48 rounded-xl sidebar`}
        >
          <div className="list-none flex flex-col justify-end items-center gap-y-5 flex-1">
            {navLinks.map((item, key) => (
              <Link
                to={item.to}
                key={key}
                className="text-md font-medium text-dark-200 hover:text-black"
              >
                {item.title}
              </Link>
            ))}

            <Link to="/auth" className="primary-button hover:primary-gradient-hover w-fit flex">
              Sign In
            </Link>
          </div>
        </div>
      </div>
    </nav>
  );
};
export default Navbar;
