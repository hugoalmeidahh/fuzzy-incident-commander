import { Skeleton } from "./Skeleton";
import "./IncidentListSkeleton.scss";

export function IncidentListSkeleton() {
  return (
    <div className="incident-list-skeleton">
      {[...Array(5)].map((_, index) => (
        <div key={index} className="incident-list-skeleton__item">
          <div className="incident-list-skeleton__header">
            <Skeleton width="60%" height="1.5rem" variant="text" />
            <Skeleton width="100px" height="1.5rem" variant="rectangular" />
          </div>
          <Skeleton width="100%" height="1rem" variant="text" />
          <Skeleton width="80%" height="1rem" variant="text" />
          <div className="incident-list-skeleton__footer">
            <Skeleton width="120px" height="1rem" variant="text" />
            <Skeleton width="100px" height="1rem" variant="text" />
          </div>
        </div>
      ))}
    </div>
  );
}
