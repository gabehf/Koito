import { Link } from "react-router";
import ArtistLinks from "./ArtistLinks";
import MediaItem, { MediaItemSkeleton } from "./primitives/MediaItem";
import {
  type Album,
  type Artist,
  type Track,
  type PaginatedResponse,
  type Ranked,
} from "api/api";

type Item = Album | Track | Artist;

const compactOnly = "hidden @max-[380px]/top-tracks:block";
const hideInCompact = "@max-[380px]/top-tracks:hidden";
const compactMediaPadding = "@max-[380px]/top-tracks:pr-0";

interface Props<T extends Ranked<Item>> {
  data: PaginatedResponse<T>;
  slug: string;
  startIndex?: number;
  separators?: ConstrainBoolean;
  ranked?: boolean;
  type: "album" | "track" | "artist";
  className?: string;
  showSeeMore?: boolean;
  compactRows?: boolean;
}
export default function TopItemList<T extends Ranked<Item>>({
  data,
  slug,
  separators,
  startIndex,
  type,
  className,
  ranked,
  showSeeMore,
  compactRows,
}: Props<T>) {
  if (startIndex) data.items.splice(0, startIndex - 1);
  return (
    <div className={`flex flex-col gap-1 ${className} min-w-[min(200px,100%)]`}>
      {data.items.map((item, index) => (
        <div
          key={`${type}-${item.item.id}`}
          style={{ fontSize: 12 }}
          className="mb-0.5"
        >
          <ItemCard
            ranked={ranked}
            rank={item.rank}
            item={item.item}
            type={type}
            compactRows={compactRows}
          />
          {separators && index !== data.items.length - 1 && (
            <div className="border-b border-(--color-bg-tertiary) mt-2" />
          )}
        </div>
      ))}
      {showSeeMore && data.has_next_page && (
        <div className="flex items-center w-full mt-2">
          <Link
            to={slug}
            className="text-[13px] sm:text-[15px] inline-block w-fit mx-auto text-(--color-fg-secondary) hover:text-(--color-fg) hover:cursor-pointer"
          >
            SEE MORE →
          </Link>
        </div>
      )}
    </div>
  );
}

function ItemCard({
  item,
  type,
  rank,
  ranked,
  compactRows,
}: {
  item: Item;
  type: "album" | "track" | "artist";
  rank: number;
  ranked?: boolean;
  compactRows?: boolean;
}) {
  const isAlbum = type === "album";
  const isArtist = type === "artist";
  const typedItem = item as Album & Track & Artist;

  const meta = isAlbum ? (
    typedItem.is_various_artists ? (
      "Various Artists"
    ) : (
      <ArtistLinks artists={[typedItem.artists[0]]} />
    )
  ) : !isArtist ? (
    <ArtistLinks artists={typedItem.artists} />
  ) : undefined;
  const plays = `${typedItem.listen_count} plays`;

  return (
    <table className="table-fixed w-full sm:text-[15px] text-[13px] border-collapse">
      <tbody>
        <tr>
          {ranked && (
            <td className="w-8 pr-3">
              <div
                className={`color-fg-secondary text-end ${rank === 1 && "color-primary"}`}
              >
                {rank.toString().padStart(2, "0")}
              </div>
            </td>
          )}
          <td
            className={`max-w-0 w-full pr-3 py-1 ${compactRows ? compactMediaPadding : ""}`}
          >
            <MediaItem
              className="gap-2"
              image={typedItem.image}
              link={`/${type}/${typedItem.id}`}
              size="sm"
              title={isArtist ? typedItem.name : typedItem.title}
              titleClassName={
                compactRows ? "@max-[380px]/top-tracks:line-clamp-none" : undefined
              }
              alt={isArtist ? typedItem.name : typedItem.title}
              meta={
                compactRows ? (
                  <>
                    {meta}{" "}
                    <span className="hidden max-w-full text-[13px] sm:text-[15px] @max-[380px]/top-tracks:inline-block">
                      <span aria-hidden="true">· </span>
                      {plays}
                    </span>
                  </>
                ) : (
                  meta
                )
              }
              lazy
            />
          </td>
          <td className={`w-[75px] ${compactRows ? hideInCompact : ""}`}>
            <div className="color-fg-secondary text-end">
              {plays}
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  );
}

interface SkeletonProps {
  count?: number;
  ranked?: boolean;
  separators?: boolean;
  type: "album" | "track" | "artist";
  className?: string;
  compactRows?: boolean;
}

export function TopItemListSkeleton({
  count = 5,
  ranked,
  type,
  className,
  compactRows,
}: SkeletonProps) {
  return (
    <div className={`flex flex-col gap-1 ${className} min-w-[min(350px,100%)]`}>
      {Array.from({ length: count }).map((_, i) => (
        <div key={i} style={{ fontSize: 12 }} className="mb-3">
          <table className="w-full table-fixed sm:text-[15px] text-[13px] border-collapse">
            <tbody>
              <tr>
                {ranked && (
                  <td className="w-8 pr-3">
                    <div className="w-5 h-3 bg-secondary animate-pulse rounded-(--border-radius)" />
                  </td>
                )}
                <td
                  className={`pr-3 py-1 ${compactRows ? compactMediaPadding : ""}`}
                >
                  <MediaItemSkeleton
                    size="sm"
                    className="gap-2"
                    subtitle={type === "track"}
                    meta={type === "album" || compactRows}
                    metaClassName={compactRows ? compactOnly : undefined}
                  />
                </td>
                <td className={`w-[75px] ${compactRows ? hideInCompact : ""}`}>
                  <div className="flex justify-end">
                    <div className="w-14 h-3 bg-secondary animate-pulse rounded-(--border-radius)" />
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      ))}
    </div>
  );
}
