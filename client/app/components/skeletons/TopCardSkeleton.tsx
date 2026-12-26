import CardHeader from "../primitives/CardHeader";
import { MediaItemSkeleton } from "../primitives/MediaItem";

interface TopCardSkeletonProps {
  header: string;
  numItems?: number;
  showArtist?: boolean;
}

export function TopCardSkeleton({
  header,
  numItems = 5,
  showArtist = false,
}: TopCardSkeletonProps) {
  return (
    <div className="w-[350px] max-w-full">
      <CardHeader isOffset>{header}</CardHeader>
      <div className="card animate-pulse" aria-hidden="true">
        <div className="relative">
          <div
            className="aspect-square w-full bg"
            style={{
              borderRadius: "var(--border-radius) var(--border-radius) 0 0",
              maskImage: "linear-gradient(to bottom, black, transparent)",
              WebkitMaskImage: "linear-gradient(to bottom, black, transparent)",
            }}
          />
          <div className="flex flex-col px-5 pt-2 pb-6 min-[380px]:absolute min-[380px]:inset-x-5 min-[380px]:bottom-10 min-[380px]:gap-2 min-[380px]:p-0">
            <div className="flex items-center max-[380px]:min-h-[1lh] max-[380px]:text-3xl">
              <div className="h-7 w-48 max-w-full bg animate-pulse rounded-(--border-radius)" />
            </div>
            <div
              className={`${showArtist ? "flex" : "hidden min-[380px]:flex"} items-center max-[380px]:min-h-[1lh]`}
            >
              <div className="h-4 w-32 max-w-full bg animate-pulse rounded-(--border-radius)" />
            </div>
            <div className="flex items-center max-[380px]:min-h-[1lh]">
              <div className="h-3 w-16 max-w-full bg animate-pulse rounded-(--border-radius)" />
            </div>
          </div>
        </div>
        <div className="flex flex-col items-start">
          {Array.from({ length: numItems - 1 }).map((_, i) => (
            <div className="w-full px-4 sm:px-6 pb-6" key={i}>
              <MediaItemSkeleton bgColor="bg" size="md" subtitle meta />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
