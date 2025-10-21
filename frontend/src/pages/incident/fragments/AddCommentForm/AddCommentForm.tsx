import { useState } from "react";
import { BdsButton, BdsTypo } from "blip-ds/dist/blip-ds-react";
import {
  VALIDATION_MESSAGES,
  UI_LABELS,
  TEXTAREA_ROWS,
} from "../../../../constants/incidents";
import "./AddCommentForm.scss";

interface AddCommentFormProps {
  onSubmit: (content: string) => Promise<void>;
  isLoading?: boolean;
}

export function AddCommentForm({
  onSubmit,
  isLoading = false,
}: AddCommentFormProps) {
  const [content, setContent] = useState("");
  const [error, setError] = useState("");

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");

    if (!content.trim()) {
      setError(VALIDATION_MESSAGES.COMMENT_REQUIRED);
      return;
    }

    try {
      await onSubmit(content);
      setContent("");
    } catch (error) {
      setError(VALIDATION_MESSAGES.COMMENT_ADD_ERROR);
    }
  };

  return (
    <div className="add-comment-form">
      <form onSubmit={handleSubmit} className="add-comment-form__form">
        <div className="add-comment-form__field">
          <textarea
            className={`add-comment-form__textarea ${
              error ? "add-comment-form__textarea--error" : ""
            }`}
            placeholder={UI_LABELS.COMMENT_PLACEHOLDER}
            value={content}
            onChange={(e) => setContent(e.target.value)}
            disabled={isLoading}
            rows={TEXTAREA_ROWS.COMMENT}
          />
          {error && (
            <BdsTypo variant="fs-12" className="add-comment-form__error">
              {error}
            </BdsTypo>
          )}
        </div>

        <div className="add-comment-form__actions">
          <BdsButton
            type="submit"
            variant="primary"
            size="standard"
            disabled={isLoading || !content.trim()}
          >
            {isLoading ? UI_LABELS.SENDING : UI_LABELS.SEND}
          </BdsButton>
        </div>
      </form>
    </div>
  );
}
