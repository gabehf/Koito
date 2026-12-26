interface Props {
  figure: string;
  text: string;
}

export default function RewindStatText(props: Props) {
  return (
    <div className="flex flex-wrap items-baseline gap-1.5">
      <div className="min-w-0 max-w-full shrink-0 text-end">
        <span
          className="
            relative inline-block max-w-full wrap-normal
            text-2xl font-semibold
          "
        >
          <span
            className="
              absolute inset-x-0 bottom-0
              -translate-x-2
              bg-(--color-primary)
              z-0
              h-0.5
            "
            aria-hidden
          />
          <span className="relative z-1">{props.figure}</span>
        </span>
      </div>
      <span className="min-w-0 text-sm">{props.text}</span>
    </div>
  );
}
