import { socials } from "../constants";

export default function Footer() {
  return (
    <section className="bg-white">
      <div className="flex p-4 justify-between items-center gap-10 max-sm:flex-col">
        <p className="text-back">
          © {new Date().getFullYear()}. All rights reserved.
        </p>

        <ul className="flex gap-5 flex-wrap">
          {socials.map((item) => (
            <a
              key={item.id}
              href={item.url}
              target="_blank"
              className="flex items-center justify-center w-10 h-10 rounded-full transition-colors hover:bg-black-6"
            >
              <img src={item.iconUrl} width={16} height={16} alt={item.title} />
            </a>
          ))}
        </ul>
      </div>
    </section>
  );
}

