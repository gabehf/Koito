import { useState, type ReactNode } from "react";
import Image from "./Image";
import { Link } from "react-router";
import type { ImageList } from "api/api";

interface Props {
  image: ImageList;
  size: "sm" | "md" | "lg";
  link: string;
  title: ReactNode;
  titleClassName?: string;
  alt: string;
  subtitle?: ReactNode;
  meta?: ReactNode;
  className?: string;
  alignTop?: boolean;
  lazy?: boolean;
}

const sizeToPx = (size: "sm" | "md" | "lg") => {
  switch (size) {
    case "sm":
      return 56;
    case "md":
      return 90;
    case "lg":
      return 125;
  }
};

const sizeToImage = (
  size: "sm" | "md" | "lg",
  img: ImageList,
  alt: string,
  lazy: boolean,
): ReactNode => {
  const px = sizeToPx(size); // 56, 90, 125

  let srcset = "";
  let sizes = "";

  switch (size) {
    case "sm":
      srcset = `${img.xs} 64w, ${img.small} 128w, ${img.medium} 300w`;
      sizes = "56px";
      break;
    case "md":
      srcset = `${img.small} 128w, ${img.medium} 300w`;
      sizes = "90px";
      break;
    case "lg":
      srcset = `${img.small} 128w, ${img.medium} 300w, ${img.large} 640w`;
      sizes = "123px";
      break;
  }

  return (
    <Image
      src={img.medium}
      size={px}
      lazy={lazy}
      alt={alt}
      srcset={srcset}
      sizes={sizes}
    />
  );
};

export default function MediaItem({
  image,
  size,
  title,
  titleClassName = "",
  link,
  subtitle,
  meta,
  alt,
  className,
  alignTop,
  lazy,
}: Props) {
  return (
    <div
      className={`flex ${alignTop ? "items-start" : "items-center"} gap-3 ${
        className ?? ""
      }`}
    >
      <Link to={link} style={{ minWidth: sizeToPx(size) }}>
        {sizeToImage(size, image, alt, lazy || false)}
      </Link>
      <div
        className="flex min-w-0 flex-col items-start"
        style={alignTop ? { marginTop: 6 } : undefined}
      >
        <Link to={link} className="max-w-full">
          <div
            className={`line-clamp-2 wrap-anywhere hover:text-(--color-fg-secondary) ${titleClassName}`}
          >
            {title}
          </div>
        </Link>
        {subtitle !== undefined && (
          <div className="text-[12px] sm:text-[14px] wrap-anywhere">
            {subtitle}
          </div>
        )}
        {meta !== undefined && (
          <div className="color-fg-secondary text-[12px] sm:text-[14px] wrap-anywhere">
            {meta}
          </div>
        )}
      </div>
    </div>
  );
}

interface SkeletonProps {
  size: "sm" | "md" | "lg";
  subtitle?: boolean;
  meta?: boolean;
  metaClassName?: string;
  className?: string;
  bgColor?: string;
  alignTop?: boolean;
}

export function MediaItemSkeleton({
  size,
  subtitle,
  meta,
  metaClassName = "",
  className,
  bgColor,
  alignTop,
}: SkeletonProps) {
  const px = sizeToPx(size);
  const titleW = size === "sm" ? 100 : size === "md" ? 140 : 180;
  const bgClass = bgColor || "bg-secondary";

  return (
    <div
      className={`flex ${alignTop ? "items-start" : "items-center"} gap-3 ${
        className ?? ""
      }`}
    >
      <div
        className={`rounded-(--border-radius) ${bgClass} animate-pulse shrink-0`}
        style={{ width: px, height: px }}
      />
      <div
        className="flex min-w-0 flex-1 flex-col items-start gap-2"
        style={alignTop ? { marginTop: 6 } : undefined}
      >
        <div
          className={`h-4 max-w-full ${bgClass} animate-pulse rounded-(--border-radius)`}
          style={{ width: titleW }}
        />
        {subtitle && (
          <div
            className={`h-3 max-w-full ${bgClass} animate-pulse rounded-(--border-radius)`}
            style={{ width: titleW * 0.7 }}
          />
        )}
        {meta && (
          <div
            className={`h-3 max-w-full ${bgClass} animate-pulse rounded-(--border-radius) ${metaClassName}`}
            style={{ width: titleW * 0.5 }}
          />
        )}
      </div>
    </div>
  );
}
