import { useEffect, useState } from "react";
import { useAuth } from "../context/AuthContext";
import { demoPeople, resetDemo, switchTo } from "./server";

/** Lets a visitor be anyone in the demo, so they can see both sides of a request or a chat. */
export default function DemoBar() {
  const { user } = useAuth();
  const [people, setPeople] = useState([]);
  useEffect(() => setPeople(demoPeople()), []);

  const home = `${process.env.NEXT_PUBLIC_BASE_PATH || ""}/`;
  function become(id) {
    switchTo(id);
    window.location.assign(home);
  }
  function startOver() {
    resetDemo();
    window.location.assign(`${home}login/`);
  }

  return (
    <div className="demo-bar">
      <span>Demo. Everything stays in this browser. Be:</span>
      {people.map((person) => (
        <button key={person.id} type="button" aria-pressed={String(user?.id) === person.id} onClick={() => become(person.id)}>
          {person.first_name}
        </button>
      ))}
      <button type="button" className="demo-reset" onClick={startOver}>Start over</button>
    </div>
  );
}
