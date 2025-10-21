import {
  BdsCard,
  BdsCardHeader,
  BdsCardBody,
  BdsCardTitle,
  BdsTypo,
  BdsIcon,
} from "blip-ds/dist/blip-ds-react";
import type { IncidentComment } from "../../types/incident";
import { formatDateToBrazilian, getRelativeTime } from "../../../../helpers";
import { CommentSkeleton } from "../../../../components/Skeleton";
import "./CommentsSection.scss";

interface CommentsSectionProps {
  comments: IncidentComment[];
  isLoading?: boolean;
}

export function CommentsSection({ comments, isLoading }: CommentsSectionProps) {
  const safeComments = Array.isArray(comments) ? comments : [];
  if (isLoading) {
    return (
      <BdsCard className="comments-section">
        <BdsCardHeader>
          <BdsCardTitle>Comentários</BdsCardTitle>
        </BdsCardHeader>
        <BdsCardBody>
          <CommentSkeleton />
        </BdsCardBody>
      </BdsCard>
    );
  }

  if (safeComments.length === 0) {
    return (
      <BdsCard className="comments-section">
        <BdsCardHeader>
          <BdsCardTitle>Comentários</BdsCardTitle>
        </BdsCardHeader>
        <BdsCardBody>
          <div className="comments-section__empty">
            <BdsIcon name="message-ballon" size="large" color="ghost"></BdsIcon>
            <BdsTypo variant="fs-14" margin={false}>
              Nenhum comentário ainda. Seja o primeiro a comentar!
            </BdsTypo>
          </div>
        </BdsCardBody>
      </BdsCard>
    );
  }

  return (
    <BdsCard className="comments-section">
      <BdsCardHeader>
        <BdsCardTitle>Comentários ({safeComments.length})</BdsCardTitle>
      </BdsCardHeader>
      <BdsCardBody>
        <div className="comments-section__list">
          {safeComments.map((comment) => (
            <div key={comment.id} className="comments-section__comment">
              <div className="comments-section__comment-content">
                <BdsTypo variant="fs-14" margin={false}>
                  {comment.content}
                </BdsTypo>
              </div>
              <div className="comments-section__comment-author">
                <BdsIcon name="avatar-user" size="small"></BdsIcon>
                <div>
                  <BdsTypo variant="fs-12" bold="bold" margin={false}>
                    {comment.user_name ||
                      comment.author_name ||
                      comment.created_by ||
                      "Usuário"}
                  </BdsTypo>
                  <BdsTypo variant="fs-10" color="ghost" margin={false}>
                    {formatDateToBrazilian(comment.created_at)}
                  </BdsTypo>
                  <BdsTypo variant="fs-10" color="ghost" margin={false}>
                    {getRelativeTime(comment.created_at)}
                  </BdsTypo>
                </div>
              </div>
            </div>
          ))}
        </div>
      </BdsCardBody>
    </BdsCard>
  );
}
