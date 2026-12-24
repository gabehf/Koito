import { useQuery } from "@tanstack/react-query";
import {
  apiFetch,
  type PaginatedResponse,
  type Ranked,
  type Track,
} from "api/api";
import { Link } from "react-router";
import TopItemList, { TopItemListSkeleton } from "./TopItemList";
import CardHeader from "./primitives/CardHeader";

interface Props {
  limit: number;
  period: string;
  className?: string;
  showSeeMore?: boolean;
  compactRows?: boolean;
  artistId?: Number;
  albumId?: Number;
}

const getTopTracks = (args: {
  limit: number;
  period: string;
  artist_id?: number;
  album_id?: number;
  page: number;
}) =>
  apiFetch<PaginatedResponse<Ranked<Track>>>("/apis/web/v1/top/tracks", args);

const TopTracks = (props: Props) => {
  const args = {
    limit: props.limit,
    period: props.period,
    artist_id: props.artistId as number | undefined,
    album_id: props.albumId as number | undefined,
    page: 0,
  };
  const { isPending, isError, data, error } = useQuery({
    queryKey: ["top/tracks", args],
    queryFn: () => getTopTracks(args),
  });

  const header = "Top tracks";
  const listClasses = props.compactRows ? "mt-7 @container/top-tracks" : "mt-7";

  if (isPending) {
    return (
      <div className={props.className}>
        <CardHeader isOffset>{header}</CardHeader>
        <div className={listClasses}>
          <TopItemListSkeleton
            count={props.limit}
            ranked
            type="track"
            compactRows={props.compactRows}
          />
        </div>
      </div>
    );
  } else if (isError) {
    return (
      <div className={props.className}>
        <CardHeader isOffset>{header}</CardHeader>
        <p className="error">Error: {error.message}</p>
      </div>
    );
  }
  if (!data.items) return;

  let params = "";
  params += props.artistId ? `&artist_id=${props.artistId}` : "";
  params += props.albumId ? `&album_id=${props.albumId}` : "";

  const slug = `/chart/top/tracks?period=${props.period}&limit=100${params}`;

  if (!data.items[0]) {
    return (
      <div className={props.className}>
        <CardHeader
          isOffset
          to={`/chart/top/tracks?period=${props.period}${params}`}
        >
          {header}
        </CardHeader>
        <p className="ml-6 mt-6">Nothing to show</p>
      </div>
    );
  }

  return (
    <div className={props.className}>
      <CardHeader
        isOffset
        to={`/chart/top/tracks?period=${props.period}${params}`}
      >
        {header}
      </CardHeader>
      <div className={listClasses}>
        <TopItemList
          ranked
          type="track"
          data={data}
          separators
          slug={slug}
          showSeeMore={props.showSeeMore}
          compactRows={props.compactRows}
        />
      </div>
    </div>
  );
};

export default TopTracks;
