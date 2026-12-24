import { useEffect } from "react";

interface Props {
  setter: Function;
  current: string;
  disableCache?: boolean;
}

export default function PeriodSelector({
  setter,
  current,
  disableCache = false,
}: Props) {
  const periods = ["day", "week", "month", "year", "all_time"];

  const periodDisplay = (str: string) => {
    return str.split("_").map((w) =>
      w
        .split("")
        .map((char, index) => (index === 0 ? char.toUpperCase() : char))
        .join("")
    )[0];
  };

  const setPeriod = (val: string) => {
    setter(val);
    if (!disableCache) {
      localStorage.setItem(
        "period_selection_" + window.location.pathname.split("/")[1],
        val
      );
    }
  };

  useEffect(() => {
    if (!disableCache) {
      const cached = localStorage.getItem(
        "period_selection_" + window.location.pathname.split("/")[1]
      );
      if (cached) {
        setter(cached);
      }
    }
  }, []);

  return (
    <div className="flex max-w-full flex-wrap justify-center gap-x-4 gap-y-2 sm:gap-x-10 grow-0 text-sm sm:text-[16px] px-3 sm:px-6 py-2 card">
      {periods.map((p) => (
        <button
          key={`period_setter_${p}`}
          className={`uppercase period-selector ${
            p === current ? "color-fg" : "color-fg-tertiary"
          }`}
          onClick={() => setPeriod(p)}
          disabled={p === current}
        >
          {periodDisplay(p)}
        </button>
      ))}
    </div>
  );
}
