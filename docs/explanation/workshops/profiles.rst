.. _exp_workshop_profiles:

.. meta::
   :description: Explanation of workshop profiles, how they are merged into
                 workshop definitions, in what order, and why conflicts are
                 errors.

Workshop profiles
=================

A workshop profile is a reusable fragment of a workshop definition.
When you launch or refresh a workshop with profiles,
|ws_markup| merges them with the definition from the project
and uses the result to build the workshop.
The definition file on disk stays as it was,
and the workshop records which profiles it uses.
For the steps, see :ref:`how_use_profiles`.


Merge order
-----------

The :samp:`default` profile, if it exists, comes first,
followed by the profiles from :samp:`--profile` in the order given,
and finally the workshop's own definition.
The :samp:`system` SDK always stays first;
the other SDKs follow the same order
and are installed in that order.
An SDK that appears more than once is kept at its first position.


Merge rules
-----------

.. list-table::
   :header-rows: 1
   :widths: 25 75

   * - Field
     - Rule
   * - :samp:`name`
     - Never merged; the workshop's name is kept.
   * - :samp:`base`, :samp:`runtime`, :samp:`cpus`, :samp:`memory`, :samp:`disk`
     - Equal values merge; if only one source sets the field, it wins;
       different values are an error.
   * - :samp:`sdks`
     - Matched by name.
       The source (store or :samp:`try-`) must match,
       and a channel is compared only when both sides set one.
       Plugs and slots are merged by name;
       identical ones are deduplicated,
       different ones are an error.
   * - :samp:`connections`
     - Combined, without duplicates.
   * - :samp:`actions`
     - Combined by name;
       the same name with different content is an error.

A conflict is never resolved silently.
The error names the field and the sources:

.. code-block:: text

   cannot merge profiles into the workshop definition: conflict on "base": "ubuntu@24.04" (workshop) vs "ubuntu@22.04" (profile go)


Profiles are self-contained
---------------------------

Each profile is validated on its own and never against the merged result.
A profile can't connect to an SDK it doesn't define,
and can't depend on what the workshop or other profiles add.
This keeps a profile valid wherever it is used.
The merged definition is validated like any other definition.


Lifecycle
---------

Profiles are read on launch and on every refresh,
so editing a profile and refreshing the workshop applies the change.
Removing a profile that a workshop uses is refused,
because the next refresh couldn't rebuild that workshop.
