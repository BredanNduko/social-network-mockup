import { useState } from 'react';

export default function MessageInput({ onSend, disabled = false }) {
  const [content, setContent] = useState('');

  function submit(event) {
    event.preventDefault();
    const value = content.trim();
    if (!value) return;
    onSend(value);
    setContent('');
  }

  return (
    <form onSubmit={submit}>
      <label>
        Message
        <input value={content} onChange={(event) => setContent(event.target.value)} placeholder="Write a message" disabled={disabled} />
      </label>
      <button className="button-primary" type="submit" disabled={disabled}>Send</button>
    </form>
  );
}
