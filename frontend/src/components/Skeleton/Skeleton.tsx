import "./Skeleton.scss";

interface SkeletonProps {
  width?: string;
  height?: string;
  variant?: "text" | "circular" | "rectangular";
  className?: string;
}

export function Skeleton({
  width = "100%",
  height = "1rem",
  variant = "rectangular",
  className = "",
}: SkeletonProps) {
  return (
    <div
      className={`skeleton skeleton--${variant} ${className}`}
      style={{ width, height }}
    />
  );
}
