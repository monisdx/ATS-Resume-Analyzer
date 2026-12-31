import { Outlet, useLocation } from "react-router-dom";
import Navbar from "../common/Navbar";
import Footer from "../common/Footer";
import Modal from "../common/Model";
import { useEffect } from "react";
import Toasts from "../common/Toasts";

export default function Default() {
  const location = useLocation();

  useEffect(() => {
    if (location.hash) {
      document
        .querySelector(`section${location.hash}`)
        ?.scrollIntoView({ behavior: "smooth" });
    } else {
      window.scrollTo({ top: 0 });
    }
  }, [location]);

  return (
    <main className="bg-[url('/images/bg-main.svg')] bg-cover">
      <Modal />
      <Toasts />
      <Navbar />
      <Outlet />
      <Footer />
    </main>
  );
}
