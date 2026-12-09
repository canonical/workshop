.. _ref_workshop_create-profile:


.. meta::
   :description: Reference documentation for the 'workshop create-profile' command

workshop create-profile
-----------------------

Create a workshop profile.

.. rubric:: Usage

.. code-block:: console

   $ workshop create-profile <NAME> [flags]

.. rubric:: Description

Create a new workshop profile in your profiles directory, usually
~/.local/share/workshop/profiles/. The command creates the profile at
<NAME>.yaml in that directory. This fails if the profile already exists.

A profile is a fragment of a workshop definition that you maintain locally.
It adds your preferred SDKs, interface connections, and configuration
to any workshop. To apply profiles, use "workshop launch --profile" or
"workshop refresh --profile". The profile named "default" is applied
to every workshop at launch and refresh.

SDKs are specified as a comma-separated list. Each SDK entry can optionally
include a channel using the <NAME>/<CHANNEL> syntax (e.g., "node/24").
Profiles cannot include project SDKs or the sketch SDK.

.. rubric:: Examples

Create a profile called "my-toolkit" with the OpenCode and Node.js SDKs:

.. code-block:: console

   $ workshop create-profile --sdks opencode,node/24 my-toolkit


.. rubric:: Flags

--sdks

   Comma-separated list of SDKs (e.g., "opencode,node/24").

