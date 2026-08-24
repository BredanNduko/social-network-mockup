import { useState } from 'react';

const EMOJIS = ['😀', '😂', '❤️', '👍', '🔥', '😢', '😮', '🎉'];

export default function MessageInput({ onSend, disabled = false }) {
  const [content, setContent] = useState('');
  const [showEmojiPicker, setShowEmojiPicker] = useState(false);

  const handleSubmit = async (event) => {
    event.preventDefault();

    const message = content.trim();

    if (!message || disabled) return;

    const success = await onSend(message);

    if (success !== false) {
      setContent('');
    }
  };

  const addEmoji = (emoji) => {
    setContent((previous) => previous + emoji);
  };

  return (
    <form onSubmit={handleSubmit}>
      <div>
        <button
          type="button"
          onClick={() => setShowEmojiPicker((value) => !value)}
          disabled={disabled}
        >
          😊
        </button>

        {showEmojiPicker && (
          <div>
            {EMOJIS.map((emoji) => (
              <button
                type="button"
                key={emoji}
                onClick={() => addEmoji(emoji)}
              >
                {emoji}
              </button>
            ))}
          </div>
        )}
      </div>

      <input
        type="text"
        value={content}
        onChange={(event) => setContent(event.target.value)}
        placeholder="Write a message..."
        disabled={disabled}
      />

      <button type="submit" disabled={disabled || !content.trim()}>
        Send
      </button>
    </form>
  );
}