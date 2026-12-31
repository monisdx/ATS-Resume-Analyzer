import type { Feature } from "../../../types";

export default function FeatureCard({
  feature: { title, text, imgPath, bg_color, color },
}: {
  feature: Feature;
}) {
  return (
    <div className="flex flex-col justify-evenly items-start bg-white border-2 border-gray-300 rounded-2xl p-8 gap-y-2">
      <div className={`flex justify-center items-center w-14 h-14 rounded-xl mb-4 ${bg_color} p-2`}>
        <div
          className={`w-7 h-7 ${color}`} 
          style={{
            maskImage: `url(${imgPath})`,
            WebkitMaskImage: `url(${imgPath})`,
            maskSize: "contain",
            WebkitMaskSize: "contain",
            maskRepeat: "no-repeat",
            WebkitMaskRepeat: "no-repeat",
            maskPosition: "center",
            WebkitMaskPosition: "center",
          }}
        />
      </div>
      <h3 className="text-black! text-2xl font-bold wrap-break-word">
        {title}
      </h3>
      <p className="text-md wrap-break-word text-gray-500">{text}</p>
    </div>
  );
}
