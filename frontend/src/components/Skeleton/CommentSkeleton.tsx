import { Skeleton } from "./Skeleton";
import "./CommentSkeleton.scss";

export function CommentSkeleton() {
  return (
    <div className="comment-skeleton">
      {[...Array(3)].map((_, index) => (
        <div key={index} className="comment-skeleton__item">
          <div className="comment-skeleton__header">
            <Skeleton width="40px" height="40px" variant="circular" />
            <div className="comment-skeleton__info">
              <Skeleton width="120px" height="1rem" variant="text" />
              <Skeleton width="80px" height="0.875rem" variant="text" />
            </div>
          </div>
          <div className="comment-skeleton__content">
            <Skeleton width="100%" height="1rem" variant="text" />
            <Skeleton width="90%" height="1rem" variant="text" />
          </div>
        </div>
      ))}
    </div>
  );
}
