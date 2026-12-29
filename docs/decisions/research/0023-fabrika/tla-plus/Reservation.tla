---------------------------- MODULE Reservation ----------------------------
EXTENDS Naturals, FiniteSets

\* One item. A1 and A2 are distinct requests from the same customer.
CONSTANTS Keys, Mode
ASSUME /\ Keys \subseteq {"A1", "A2", "B1"}
       /\ Mode \in {"Normal", "NoRecheck", "ByCustomer", "ForgetKey"}

Customer(k) == IF k = "B1" THEN "B" ELSE "A"
VARIABLES status, expired, receipts
vars == <<status, expired, receipts>>

\* Observers remember past expirations and which request got a confirmation.
\* The implementation may consult status only.
Init ==
    /\ status = [k \in Keys |-> "New"]
    /\ expired = {} /\ receipts = {}

With(s) == {k \in Keys : status[k] = s}
Occupied == With("Held") \cup With("Sold")

\* A read of available inventory can be stale by the time the write runs.
ReadFree(k) ==
    /\ status[k] = "New" /\ Occupied = {}
    /\ status' = [status EXCEPT ![k] = "Pending"]
    /\ UNCHANGED <<expired, receipts>>

Commit(k) ==
    /\ status[k] = "Pending"
    /\ status' = [status EXCEPT ![k] =
           IF Occupied = {} \/ Mode = "NoRecheck" THEN "Held" ELSE "Rejected"]
    /\ UNCHANGED <<expired, receipts>>

Expire(k) ==
    /\ status[k] = "Held"
    /\ status' = [status EXCEPT ![k] = "Expired"]
    /\ expired' = expired \cup {k}
    /\ UNCHANGED receipts

\* The action succeeds only if the requested reservation is still held.
\* A delayed request may refer to an earlier reservation for this customer.
Confirm(request, held) ==
    /\ status[held] = "Held"
    /\ \/ request = held
       \/ /\ Mode = "ByCustomer" /\ status[request] = "Expired"
          /\ Customer(request) = Customer(held)
    /\ status' = [status EXCEPT ![held] = "Sold"]
    /\ receipts' = receipts \cup {request}
    /\ UNCHANGED expired

\* Rejected late confirmations and idempotent retries are stuttering steps.
\* This mutation forgets that the reservation key was already consumed.
Replay(k) ==
    /\ status[k] = "Expired" /\ Occupied = {} /\ Mode = "ForgetKey"
    /\ status' = [status EXCEPT ![k] = "Held"]
    /\ UNCHANGED <<expired, receipts>>

WriteAny == \E k \in Keys : Commit(k)
ExpireAny == \E k \in Keys : Expire(k)
Next ==
    \/ \E k \in Keys : ReadFree(k) \/ Replay(k)
    \/ WriteAny \/ ExpireAny
    \/ \E r, h \in Keys : Confirm(r, h)
    \/ /\ With("Pending") = {} /\ With("Held") = {} /\ UNCHANGED vars

WithoutExpiryFairness == Init /\ [][Next]_vars /\ WF_vars(WriteAny)
Spec == WithoutExpiryFairness /\ WF_vars(ExpireAny)

TypeOK ==
    /\ status \in [Keys -> {"New", "Pending", "Held", "Rejected", "Expired", "Sold"}]
    /\ expired \subseteq Keys /\ receipts \subseteq Keys
Capacity == Cardinality(Occupied) <= 1
ExactConfirmation == receipts = With("Sold")
ExpiryFinal == expired \subseteq With("Expired")
Settles == \A k \in Keys : (status[k] \in {"Pending", "Held"})
                            ~> (status[k] \in {"Rejected", "Sold", "Expired"})

\* Negative reachability probes. Each should produce a witness.
NoContention == Cardinality(With("Pending")) < 2
NoSecondHold == ~("A1" \in expired /\ status["A2"] = "Held")
NoSale == With("Sold") = {}
=============================================================================
