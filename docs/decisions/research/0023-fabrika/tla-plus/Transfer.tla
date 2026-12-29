----------------------------- MODULE Transfer -----------------------------
EXTENDS Naturals

\* One action_id. Initially commit_prepared(C) is durable, parent(C) = P.
\* X is somebody else's commit on P. CX is somebody else's commit on C.
\* The journal contains task_transferred exactly when pc = "Done".
CONSTANTS Mode, MaxCrashes, AllowReset
VARIABLES pc, tip, crashes, writes, advanced
vars == <<pc, tip, crashes, writes, advanced>>

\* writes and advanced are history for the observer, never recovery inputs.
Init ==
    /\ pc = "Check" /\ tip = "P"
    /\ crashes = 0 /\ writes = 0 /\ advanced = FALSE

InHistory == tip \in {"C", "CX"}
Finished == pc \in {"Done", "Align"}

Check ==
    /\ pc = "Check"
    /\ pc' = IF tip = "P" THEN "Publish" ELSE "Align"
    /\ UNCHANGED <<tip, crashes, writes, advanced>>

\* One atomic update-ref, conditional on the expected old OID.
Publish ==
    /\ pc = "Publish"
    /\ IF tip = "P" \/ Mode = "NoCAS"
          THEN /\ tip' = "C" /\ writes' = writes + 1 /\ pc' = "Record"
          ELSE /\ UNCHANGED <<tip, writes>> /\ pc' = "Align"
    /\ UNCHANGED <<crashes, advanced>>

Record ==
    /\ pc = "Record" /\ pc' = "Done"
    /\ UNCHANGED <<tip, crashes, writes, advanced>>

\* After a crash, only the prepared identity and current Git history
\* are available. A nonmatching branch requires new alignment.
Recognized == CASE Mode = "AnyTip" -> TRUE
                [] Mode = "TipOnly" -> tip = "C"
                [] OTHER -> InHistory
Recover ==
    /\ pc = "Retry"
    /\ pc' = IF tip = "P" THEN "Check"
             ELSE IF Recognized THEN "Record" ELSE "Align"
    /\ UNCHANGED <<tip, crashes, writes, advanced>>

Crash ==
    /\ pc \in {"Check", "Publish", "Record"} /\ crashes < MaxCrashes
    /\ pc' = "Retry" /\ crashes' = crashes + 1
    /\ UNCHANGED <<tip, writes, advanced>>

Advance ==
    /\ ~Finished /\ tip \in {"P", "C"}
    /\ tip' = IF tip = "P" THEN "X" ELSE "CX"
    /\ advanced' = TRUE
    /\ UNCHANGED <<pc, crashes, writes>>

\* Sensitivity experiment: undo the update while the process is down.
Reset ==
    /\ AllowReset /\ pc = "Retry" /\ tip = "C"
    /\ tip' = "P" /\ UNCHANGED <<pc, crashes, writes, advanced>>

Drive == Check \/ Publish \/ Record \/ Recover
Next == Drive \/ Crash \/ Advance \/ Reset \/ (Finished /\ UNCHANGED vars)
WithoutFairness == Init /\ [][Next]_vars
Spec == WithoutFairness /\ WF_vars(Drive)

TypeOK ==
    /\ pc \in {"Check", "Publish", "Record", "Retry", "Done", "Align"}
    /\ tip \in {"P", "C", "X", "CX"} /\ crashes \in 0..MaxCrashes
    /\ writes \in 0..(MaxCrashes + 1) /\ advanced \in BOOLEAN

KeepOther == advanced => tip \in {"X", "CX"}
SoundRecord == (pc = "Done") => InHistory
AtMostOnce == writes <= 1
ValidConflict == (pc = "Align") => tip # "P"
FinishPublished == InHistory ~> (pc = "Done")
Resolve == <>Finished

\* Expected counterexamples show that both races are reachable.
NoRetryOnDescendant == ~(pc = "Retry" /\ tip = "CX")
NoContestedBase == ~(pc = "Publish" /\ tip = "X")
=============================================================================
