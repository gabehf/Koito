import Rewind from "~/components/rewind/Rewind";
import { type RewindStats } from "api/api";
import { useState } from "react";
import type { LoaderFunctionArgs } from "react-router";
import { useLoaderData, useLocation, useNavigate } from "react-router";
import { getRewindParams } from "~/utils/utils";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { useAppContext } from "~/providers/AppProvider";

const months = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December",
];

const parseParams = (
  params: URLSearchParams,
): { year: number; month?: number } => {
  const rawYear = params.get("year");
  const rawMonth = params.get("month");

  if (!rawYear && !rawMonth) return getRewindParams();
  if (rawYear && rawMonth)
    return { year: parseInt(rawYear), month: parseInt(rawMonth) };
  if (rawYear) return { year: parseInt(rawYear) };

  const month = parseInt(rawMonth!);
  const now = new Date();
  const currentYear = now.getFullYear();
  const currentMonth = now.getMonth() + 1;
  return { year: month <= currentMonth ? currentYear : currentYear - 1, month };
};

export async function clientLoader({ request }: LoaderFunctionArgs) {
  const url = new URL(request.url);
  const { year, month } = parseParams(url.searchParams);

  const res = await fetch(`/apis/web/v1/summary?year=${year}&month=${month}`);
  if (!res.ok) throw new Response("Failed to load summary", { status: 500 });

  const stats: RewindStats = await res.json();
  stats.title = `Your ${month && month > 0 ? months[month - 1] : ""} ${year} Rewind`;
  return { stats };
}

export default function RewindPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { stats } = useLoaderData<{ stats: RewindStats }>();
  const { firstActivity } = useAppContext();

  const { year: loadedYear, month: loadedMonth } = parseParams(
    new URLSearchParams(location.search),
  );

  const [year, setYear] = useState(loadedYear);
  const [showYearly, setShowYearly] = useState(
    !loadedMonth || loadedMonth === 0,
  );
  const [showTime, setShowTime] = useState(false);

  const updateParams = (updates: Record<string, string | null>) => {
    const nextParams = new URLSearchParams(location.search);
    for (const [key, val] of Object.entries(updates)) {
      val !== null ? nextParams.set(key, val) : nextParams.delete(key);
    }
    navigate(`/rewind?${nextParams.toString()}`, { replace: false });
  };

  const navigateMonth = (newMonth: number) => {
    updateParams({ year: year.toString(), month: newMonth.toString() });
  };

  const navigateYear = (direction: "prev" | "next") => {
    setYear(direction === "next" ? year + 1 : year - 1);
  };

  // month is 0-indexed (array index), matching JS Date convention
  function isFuture(month: number, year: number) {
    return new Date(year, month + 1) > new Date();
  }

  function isBeforeFirstActivity(month: number, year: number) {
    return !!firstActivity && new Date(year, month + 1) < firstActivity;
  }

  function isUnavailable(monthIndex: number, year: number) {
    return (
      isFuture(monthIndex, year) || isBeforeFirstActivity(monthIndex, year)
    );
  }

  const pgTitle = `${stats.title} - Koito`;

  return (
    <div className="w-full min-h-screen">
      <title>{pgTitle}</title>
      <meta property="og:title" content={pgTitle} />
      <meta name="description" content={pgTitle} />
      <div className="flex w-full flex-col items-center gap-10 mx-auto mt-5 px-3 sm:px-5 md:px-10 lg:mt-15 lg:w-19/20 lg:flex-row lg:items-start wrap-anywhere">
        <div className="w-full max-w-[250px] shrink-0">
          <div className="flex flex-col items-center gap-4 mt-4 sm:mt-14">
            {!showYearly && (
              <>
                <div className="flex w-full items-center gap-2">
                  <button
                    onClick={() => navigateYear("prev")}
                    className="shrink-0 p-2 disabled:opacity-0"
                    aria-label="Previous year"
                    disabled={
                      new Date(year - 1, loadedMonth || 0) > new Date() ||
                      (firstActivity && year - 1 < firstActivity.getFullYear())
                    }
                  >
                    <ChevronLeft size={20} />
                  </button>
                  <p className="min-w-0 flex-1 font-medium text-xl text-center">
                    {year}
                  </p>
                  <button
                    onClick={() => navigateYear("next")}
                    className="shrink-0 p-2 disabled:opacity-0"
                    aria-label="Next year"
                    disabled={isFuture(0, year + 1)}
                  >
                    <ChevronRight size={20} />
                  </button>
                </div>
                <div className="grid w-full grid-cols-2 gap-2">
                  {months.map((m, i) => {
                    const isSelected =
                      loadedMonth !== undefined &&
                      i === loadedMonth - 1 &&
                      loadedYear === year;
                    const unavailable = isUnavailable(i, year);
                    return (
                      <button
                        key={m}
                        className={`px-2 py-2 rounded-(--border-radius)
                          ${isSelected ? "card" : "border-1 border-(--color-bg)"}
                          ${unavailable ? "color-fg-tertiary" : "hover:bg-(--color-bg-secondary)"}
                        `}
                        onClick={() => navigateMonth(i + 1)}
                        disabled={unavailable || isSelected}
                        aria-label={m}
                        aria-pressed={isSelected}
                      >
                        {m.substring(0, 3)}
                      </button>
                    );
                  })}
                </div>
              </>
            )}
            {showYearly && firstActivity && (
              <div className="grid w-full grid-cols-2 gap-2">
                {Array.from(
                  {
                    length:
                      new Date().getFullYear() - firstActivity.getFullYear(),
                  },
                  (_, index) => firstActivity.getFullYear() + index,
                ).map((y) => (
                  <button
                    key={y}
                    className={`px-2 py-2 rounded-(--border-radius) hover:bg-(--color-bg-secondary)
                      ${y === loadedYear && !loadedMonth ? "card" : "border-1 border-(--color-bg)"}
                    `}
                    onClick={() => {
                      setYear(y);
                      updateParams({ year: y.toString(), month: null });
                    }}
                    disabled={(!loadedMonth || loadedMonth === 0) && y === loadedYear}
                    aria-pressed={(!loadedMonth || loadedMonth === 0) && y === loadedYear}
                  >
                    {y}
                  </button>
                ))}
              </div>
            )}
            <div className="flex items-center gap-2">
              <input
                  id="show-time-checkbox"
                  type="checkbox"
                  className="shrink-0"
                checked={showTime}
                onChange={(e) => setShowTime(e.target.checked)}
              />
              <label htmlFor="show-time-checkbox">Show time listened?</label>
            </div>
          </div>
        </div>
        <div className="flex w-full min-w-0 max-w-full flex-col items-center gap-4 lg:w-auto">
          <div
            className="mb-4 flex w-full flex-wrap justify-center gap-x-6 gap-y-2 sm:w-2/3 sm:justify-around"
            role="group"
            aria-label="Rewind period"
          >
            <button
              className="period-selector"
              onClick={() => setShowYearly(false)}
              disabled={!showYearly}
              aria-pressed={!showYearly}
            >
              MONTHLY
            </button>
            <button
              className="period-selector"
              onClick={() => setShowYearly(true)}
              disabled={showYearly}
              aria-pressed={showYearly}
            >
              YEARLY
            </button>
          </div>
          {stats && <Rewind stats={stats} includeTime={showTime} />}
        </div>
      </div>
    </div>
  );
}
